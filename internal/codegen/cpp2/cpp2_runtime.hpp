// cpp2_runtime.hpp — the cpp2 target's clean-room runtime (SPEC §4.3,
// docs/PACKET-WIRE-ALGORITHM.md §1, docs/SPEC-TABLES.md §3,
// docs/FIXED-FORM-ALGORITHM.md §1–§4). Implemented from the specification
// pages only; it is the single wire core every cpp2 emitter output links
// against. Header-only: every entry point is inline.
#pragma once

#include <cstdint>
#include <cstddef>
#include <cstring>
#include <string>
#include <vector>
#include <stdexcept>
#include <algorithm>

namespace cpp2rt {

// ---- error classes (docs/SPEC-TABLES.md §3, §4) ----

// Refused is the terminal read verdict: a decode stopped, nothing further has
// a defined position, and the output object is unspecified (SPEC §5).
struct Refused : std::runtime_error {
    explicit Refused(const char* reason) : std::runtime_error(reason) {}
};

// InvalidValue is the write-side refusal for a value its declaration does not
// admit — a ranged scalar off its bounds, a length past N (SPEC §5.1).
struct InvalidValue : std::runtime_error {
    explicit InvalidValue(const char* reason) : std::runtime_error(reason) {}
};

// LoadReport is a table load's counter, one per load (docs/SPEC-TABLES.md §4):
// the events a clean read may still raise. `refused` is set exactly when the
// load is refused; a clean read is refused == false.
struct LoadReport {
    int64_t unknown = 0;   // an id this build cannot name, counted once each
    int64_t widened = 0;   // a payload read into a wider cell (§4)
    bool refused = false;
    const char* reason = nullptr;   // recommended diagnostic, never compared
};

// ---- LSB-first packet stream (PACKET-WIRE-ALGORITHM.md §1) ----

inline void storeLE64(uint8_t* p, uint64_t v) {
    for (int i = 0; i < 8; i++) p[i] = (uint8_t)(v >> (8 * i));
}
inline uint64_t loadLE64(const uint8_t* p) {
    uint64_t v = 0;
    for (int i = 0; i < 8; i++) v |= (uint64_t)p[i] << (8 * i);
    return v;
}

// A write buffer: a multiple of 8 bytes, at least T.MaxBytes. Bits pack low to
// high into a scratch qword, stored little-endian a qword at a time.
struct BitWriter {
    std::vector<uint8_t> data;
    uint64_t scratch = 0;
    int scratch_bits = 0;
    int64_t bits_written = 0;
    int64_t word_index = 0;

    void reserve(int64_t bytes) { data.assign((size_t)bytes, 0); }

    // n in [1,32]; value in [0, 2^n - 1]
    void putBits(uint64_t value, int n) {
        scratch |= value << scratch_bits;
        int nw = scratch_bits + n;
        if (nw >= 64) {
            storeLE64(data.data() + 8 * word_index, scratch);
            word_index += 1;
            int shift = 64 - scratch_bits;
            scratch = (shift >= 64) ? 0 : (value >> shift);
            scratch_bits = nw - 64;
        } else {
            scratch_bits = nw;
        }
        bits_written += n;
    }

    // n in [1,64]: low 32 bits first (PACKET-WIRE-ALGORITHM.md §1.4)
    void putValue(uint64_t value, int n) {
        if (n <= 32) {
            putBits(value, n);
        } else {
            putBits(value, 32);
            putBits(value >> 32, n - 32);
        }
    }

    // align to the next byte boundary with zero padding
    void align() {
        int rem = (int)(bits_written % 8);
        if (rem != 0) putBits(0, 8 - rem);
    }

    // flush the trailing scratch qword and return the byte length
    int64_t finish() {
        if (scratch_bits != 0) {
            storeLE64(data.data() + 8 * word_index, scratch);
            word_index += 1;
            scratch = 0;
            scratch_bits = 0;
        }
        return (bits_written + 7) / 8;
    }
};

// A read cursor: the allocation extends at least 8 bytes past num_bytes.
struct BitReader {
    const uint8_t* data;
    int64_t num_bytes;
    int64_t bits_read = 0;
    bool failed = false;

    BitReader(const uint8_t* d, int64_t n) : data(d), num_bytes(n) {}

    // n in [1,32]
    uint32_t getBits(int n) {
        if (failed) return 0;
        if (bits_read + n > 8 * num_bytes) { failed = true; return 0; }
        uint64_t window = loadLE64(data + (bits_read >> 3));
        uint32_t out = (uint32_t)(window >> (bits_read & 7)) & (uint32_t)(((uint64_t)1 << n) - 1);
        bits_read += n;
        return out;
    }

    // n in [1,64]
    uint64_t getValue(int n) {
        if (n <= 32) return getBits(n);
        uint64_t lo = getBits(32);
        uint64_t hi = getBits(n - 32);
        return (hi << 32) | lo;
    }

    // refuse nonzero padding (PACKET-WIRE-ALGORITHM.md §1.2)
    void align() {
        int rem = (int)(bits_read % 8);
        if (rem != 0) {
            uint32_t v = getBits(8 - rem);
            if (v != 0) failed = true;
        }
    }

    // END: refuse a whole trailing byte or nonzero tail padding (§1, §3)
    bool end() {
        if (failed) return false;
        int64_t remaining = 8 * num_bytes - bits_read;
        if (remaining >= 8) return false;
        if (remaining == 0) return true;
        uint32_t v = getBits((int)remaining);
        if (v != 0) return false;
        return !failed;
    }
};

// ---- IEEE-754 finite checks (SPEC §4.3) ----

inline bool finite32(float f) {
    uint32_t bits;
    std::memcpy(&bits, &f, 4);
    return (bits & 0x7F800000u) != 0x7F800000u;
}
inline bool finite64(double d) {
    uint64_t bits;
    std::memcpy(&bits, &d, 8);
    return (bits & 0x7FF0000000000000ull) != 0x7FF0000000000000ull;
}

// ---- strict UTF-8 (SPEC §4.7, Unicode Table 3-7; PACKET-WIRE-ALGORITHM.md §3.6) ----

inline bool utf8Valid(const uint8_t* data, int64_t n) {
    int64_t i = 0;
    while (i < n) {
        uint8_t c = data[i];
        if (c < 0x80) { i += 1; continue; }
        int len;
        uint32_t cp;
        if ((c & 0xE0) == 0xC0) { len = 2; cp = c & 0x1Fu; if (cp == 0) return false; }
        else if ((c & 0xF0) == 0xE0) { len = 3; cp = c & 0x0Fu; }
        else if ((c & 0xF8) == 0xF0) { len = 4; cp = c & 0x07u; }
        else return false;  // bare continuation, 0xF8..0xFF
        if (i + len > n) return false;  // truncated
        for (int k = 1; k < len; k++) {
            uint8_t b = data[i + k];
            if ((b & 0xC0) != 0x80) return false;
            cp = (cp << 6) | (b & 0x3Fu);
        }
        if ((len == 2 && cp < 0x80) || (len == 3 && cp < 0x800) || (len == 4 && cp < 0x10000)) return false;  // overlong
        if (cp >= 0xD800 && cp <= 0xDFFF) return false;  // surrogate
        if (cp > 0x10FFFF) return false;
        i += len;
    }
    return true;
}

// ---- canonical unsigned LEB128 (docs/SPEC-TABLES.md §3) ----

inline void appendUleb(std::vector<uint8_t>& out, uint64_t v) {
    do {
        uint8_t b = (uint8_t)(v & 0x7F);
        v >>= 7;
        if (v != 0) b |= 0x80u;
        out.push_back(b);
    } while (v != 0);
}

// decodeUleb reads one canonical unsigned LEB128 from data[pos..n). It returns
// false on exhaustion, a non-minimal spelling, or an encoding past 64 bits.
inline bool decodeUleb(const uint8_t* data, int64_t n, int64_t& pos, uint64_t& out) {
    uint64_t result = 0;
    int shift = 0;
    for (int i = 0; i < 10; i++) {
        if (pos >= n) return false;
        uint8_t b = data[pos++];
        if (i == 9 && (b & 0x7Eu) != 0) return false;  // value bits above bit 63
        result |= (uint64_t)(b & 0x7Fu) << shift;
        if ((b & 0x80u) == 0) {
            if (i > 0 && b == 0x00) return false;  // non-minimal
            out = result;
            return true;
        }
        shift += 7;
    }
    return false;  // continuation past ten bytes
}

// ---- fnv1a64, the table wire's identity (docs/SPEC-TABLES.md §5) ----

inline uint64_t fnv1a64(const char* name, size_t len) {
    uint64_t h = 0xCBF29CE484222325ull;
    for (size_t i = 0; i < len; i++) {
        h ^= (uint64_t)(uint8_t)name[i];
        h *= 0x00000100000001B3ull;
    }
    return h;
}
inline uint64_t fnv1a64(const std::string& s) { return fnv1a64(s.data(), s.size()); }

// ---- the Form-1 table writer (docs/SPEC-TABLES.md §3) ----

class TableWriter {
public:
    void start() { body_.clear(); ids_.clear(); }

    // field header: reference (interned) then the kind byte
    void field(uint64_t id, uint8_t kind) {
        appendUleb(body_, (uint64_t)reference(id));
        body_.push_back(kind);
    }

    // fixed-width payload stores, little-endian
    void putU8(uint8_t v) { body_.push_back(v); }
    void putU16(uint16_t v) { body_.push_back((uint8_t)v); body_.push_back((uint8_t)(v >> 8)); }
    void putU32(uint32_t v) {
        for (int i = 0; i < 4; i++) body_.push_back((uint8_t)(v >> (8 * i)));
    }
    void putU64(uint64_t v) {
        for (int i = 0; i < 8; i++) body_.push_back((uint8_t)(v >> (8 * i)));
    }
    void putBool(bool v) { body_.push_back(v ? 1 : 0); }

    // finish: form byte, body, terminator, id table, entry count
    void finish(std::vector<uint8_t>& out) {
        out.clear();
        out.reserve(1 + body_.size() + 1 + 8 * ids_.size() + 8);
        out.push_back(1);  // form byte
        out.insert(out.end(), body_.begin(), body_.end());
        out.push_back(0);  // body terminator
        for (uint64_t id : ids_) {
            for (int i = 0; i < 8; i++) out.push_back((uint8_t)(id >> (8 * i)));
        }
        uint64_t count = (uint64_t)ids_.size();
        for (int i = 0; i < 8; i++) out.push_back((uint8_t)(count >> (8 * i)));
    }

    const std::vector<uint8_t>& body() const { return body_; }

private:
    std::vector<uint64_t> ids_;
    std::vector<uint8_t> body_;

    int64_t reference(uint64_t id) {
        for (size_t i = 0; i < ids_.size(); i++) {
            if (ids_[i] == id) return (int64_t)i + 1;
        }
        ids_.push_back(id);
        return (int64_t)ids_.size();
    }
};

// ---- the Form-1 table reader (docs/SPEC-TABLES.md §3, §4) ----

class TableReader {
public:
    // open reads the form byte first, then the id table from the end. Returns
    // false and sets report.refused on a malformed or unknown form.
    bool open(const uint8_t* data, int64_t n, LoadReport& report) {
        if (n < 9) { report.refused = true; report.reason = "truncated"; return false; }
        uint8_t form = data[0];
        if (form != 1) {
            report.refused = true;
            report.reason = (form == 2) ? "message_form_as_file" : "newer_form";
            return false;
        }
        uint64_t count = 0;
        for (int i = 0; i < 8; i++) count |= (uint64_t)data[n - 8 + i] << (8 * i);
        if (count > 4096) { report.refused = true; report.reason = "wire_damaged"; return false; }
        if (8 * (int64_t)count + 8 > n - 1) { report.refused = true; report.reason = "wire_damaged"; return false; }
        entry_start_ = n - 8 - 8 * (int64_t)count;
        ids_.clear();
        ids_.reserve((size_t)count);
        for (uint64_t i = 0; i < count; i++) {
            uint64_t id = 0;
            for (int b = 0; b < 8; b++) id |= (uint64_t)data[entry_start_ + 8 * (int64_t)i + b] << (8 * b);
            ids_.push_back(id);
        }
        if (!idsDistinct(report)) return false;
        seen_.assign((size_t)count + 1, false);
        data_ = data;
        n_ = n;
        pos_ = 1;          // body begins after the form byte
        ended_ = false;
        next_expected_ = 1;
        body_end_ = entry_start_;
        return true;
    }

    // nextField reads the next header. 1 = field, 0 = terminator, -1 = damage.
    int nextField(uint64_t& ref, uint8_t& kind) {
        uint64_t r = 0;
        if (!decodeUleb(data_, body_end_, pos_, r)) { fail(); return -1; }
        if (r == 0) { ended_ = true; return 0; }
        if (r > ids_.size()) { fail(); return -1; }
        if (r < (uint64_t)next_expected_) {
            // a reuse is lawful only for an already-seen reference
            if (!seen_[r]) { fail(); return -1; }  // out of first-use order
        } else if (r == (uint64_t)next_expected_) {
            seen_[r] = true;
            next_expected_ += 1;
        } else {
            fail();  // a reference skipped a first-use slot
            return -1;
        }
        if (pos_ >= body_end_) { fail(); return -1; }
        kind = data_[pos_++];
        ref = r;
        return 1;
    }

    uint64_t resolve(uint64_t ref) const {
        if (ref == 0 || ref > ids_.size()) return 0;
        return ids_[(size_t)ref - 1];
    }

    bool ok() const { return !failed_; }
    void fail() { failed_ = true; }

    // fixed-width payload reads
    uint8_t getU8() {
        if (pos_ + 1 > body_end_) { fail(); return 0; }
        return data_[pos_++];
    }
    uint16_t getU16() {
        if (pos_ + 2 > body_end_) { fail(); return 0; }
        uint16_t v = (uint16_t)data_[pos_] | (uint16_t)(data_[pos_ + 1] << 8);
        pos_ += 2;
        return v;
    }
    uint32_t getU32() {
        if (pos_ + 4 > body_end_) { fail(); return 0; }
        uint32_t v = 0;
        for (int i = 0; i < 4; i++) v |= (uint32_t)data_[pos_ + i] << (8 * i);
        pos_ += 4;
        return v;
    }
    uint64_t getU64() {
        if (pos_ + 8 > body_end_) { fail(); return 0; }
        uint64_t v = 0;
        for (int i = 0; i < 8; i++) v |= (uint64_t)data_[pos_ + i] << (8 * i);
        pos_ += 8;
        return v;
    }
    uint64_t getUleb() {
        uint64_t v = 0;
        if (!decodeUleb(data_, body_end_, pos_, v)) { fail(); return 0; }
        return v;
    }

    // skip an unknown field's payload by its kind byte (§3's skip rules)
    void skip(uint8_t kind) {
        if (failed_) return;
        switch (kind) {
            case 1: case 2: case 3: case 4: case 5:
            case 6: case 7: case 8: case 9:
            case 10: case 11:
            case 18: case 19:
            case 20: case 21: case 22: case 23: case 24:
            case 25: case 26: case 27: case 28: case 29:
            case 36: {
                int w = kindWidth(kind);
                if (pos_ + w > body_end_) { fail(); return; }
                pos_ += w;
                return;
            }
            case 17: case 30: { (void)getUleb(); return; }
            case 12: case 13: case 14: case 16: case 32: {
                uint64_t L = getUleb();
                if (pos_ + (int64_t)L > body_end_) { fail(); return; }
                pos_ += (int64_t)L;
                return;
            }
            case 15: {
                uint64_t arm = getUleb();
                if (arm == 0) return;
                uint8_t k = getU8();
                uint64_t L = getUleb();
                (void)k;
                if (pos_ + (int64_t)L > body_end_) { fail(); return; }
                pos_ += (int64_t)L;
                return;
            }
            default:
                fail();  // a kind a reader does not know is damage
                return;
        }
    }

    // verify the body ended exactly at the id table and every entry was used
    bool verify(LoadReport& report) {
        if (failed_) { report.refused = true; report.reason = "wire_damaged"; return false; }
        if (!ended_) { report.refused = true; report.reason = "wire_damaged"; return false; }
        if (pos_ != body_end_) { report.refused = true; report.reason = "wire_damaged"; return false; }
        if ((int64_t)next_expected_ - 1 != (int64_t)ids_.size()) {
            report.refused = true;
            report.reason = "wire_damaged";  // an unused entry: out of first-use order
            return false;
        }
        return true;
    }

private:
    const uint8_t* data_ = nullptr;
    int64_t n_ = 0;
    int64_t entry_start_ = 0;
    int64_t body_end_ = 0;
    int64_t pos_ = 0;
    bool ended_ = false;
    bool failed_ = false;
    int64_t next_expected_ = 1;
    std::vector<uint64_t> ids_;
    std::vector<bool> seen_;

    static int kindWidth(uint8_t kind) {
        switch (kind) {
            case 1: case 2: case 6: case 20: case 25: return 1;
            case 3: case 7: case 21: case 26: return 2;
            case 4: case 8: case 10: case 22: case 27: return 4;
            case 5: case 9: case 11: case 23: case 28: case 36: return 8;
            case 18: case 19: case 24: case 29: return 16;
            default: return 0;
        }
    }

    bool idsDistinct(LoadReport& report) {
        std::vector<uint64_t> copy = ids_;
        std::sort(copy.begin(), copy.end());
        for (size_t i = 1; i < copy.size(); i++) {
            if (copy[i] == copy[i - 1]) { report.refused = true; report.reason = "wire_damaged"; return false; }
        }
        return true;
    }
};

} // namespace cpp2rt

// ---- per-slot runtime headers (docs/PORT-CPP2.md, "THE SLOTS") ----
// One header per slot, pre-wired and empty at foundation; every emitted unit
// includes them so a slot's runtime half lands beside its emitter half.
#include "slot_f01-fixed-form-core.hpp"
#include "slot_f02-fixed-form-evolution.hpp"
#include "slot_f03-block-form.hpp"
#include "slot_f04-cook-form.hpp"
#include "slot_f05-reflection-descriptors.hpp"
#include "slot_f06-cards-table.hpp"
#include "slot_p01-const-enum-flags.hpp"
#include "slot_p02-int-bits.hpp"
#include "slot_p03-ranged-int.hpp"
#include "slot_p04-floats-compressed.hpp"
#include "slot_p05-int128-fixed.hpp"
#include "slot_p06-strings-bytes.hpp"
#include "slot_p07-packet-arrays.hpp"
#include "slot_p08-packet-structs-unions.hpp"
#include "slot_t01-table-scalars.hpp"
#include "slot_t02-table-floats.hpp"
#include "slot_t03-table-int128-fixed.hpp"
#include "slot_t04-table-strings-bytes.hpp"
#include "slot_t05-table-blobs.hpp"
#include "slot_t06-table-by-value-pointers.hpp"
#include "slot_t07-table-fixed-counted-arrays.hpp"
#include "slot_t08-table-unbounded-lists.hpp"
#include "slot_t09-table-pointer-lists.hpp"
#include "slot_t10-table-keyed-arrays.hpp"
#include "slot_t11-table-maps.hpp"
#include "slot_t12-table-optionals.hpp"
#include "slot_t13-table-unions-table-arms.hpp"
#include "slot_t14-table-unions-any-arm.hpp"
#include "slot_t15-table-packet-types.hpp"
#include "slot_t16-table-64bit-id-vocab.hpp"
#include "slot_t17-table-defaults-renames.hpp"
#include "slot_t18-table-widening-evolution.hpp"
#include "slot_t19-table-retain-unknown.hpp"
#include "slot_t20-table-message-form.hpp"
#include "slot_t21-table-json-read.hpp"
#include "slot_t22-table-json-write.hpp"
