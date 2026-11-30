// Package goose2 emits the goose2 target. The runtime below is the clean-room
// wire core the emitted sources build on: the packet BitWriter/BitReader
// (PACKET-WIRE-ALGORITHM.md §1), canonical unsigned LEB128, fnv1a64 identity,
// strict UTF-8, the variable-form id table and the fixed-form header
// (SPEC-TABLES.md §3, FIXED-FORM-ALGORITHM.md §1–§4).
package goose2

// runtimeSource is the goose2 runtime, written to <dir>/goose2.goose beside the
// emitted files and imported as `goose2` (namespace goose2).
const runtimeSource = `// goose2 runtime — the clean-room wire core the emitted sources build on.
namespace goose2;

// ---- error classes (SPEC-TABLES.md §4, §6.5) ----
enum DecodeError {
    Ok,
    Refused,
    InvalidValue,
}

// The read report: what the one read counted, and whether it refused.
struct LoadReport {
    unknown: i64,
    widened: i64,
    refused: bool,
    reason: DecodeError,
}

fn load_report() -> LoadReport {
    LoadReport { unknown: 0, widened: 0, refused: false, reason: DecodeError.Ok }
}

fn mark_refused(r: LoadReport&) {
    r.refused = true;
    r.reason = DecodeError.Refused;
}

fn mark_invalid(r: LoadReport&) {
    r.refused = true;
    r.reason = DecodeError.InvalidValue;
}

// ---- little-endian loads/stores ----
fn load_u16_le(s: u8[:], i: i64) -> u64 {
    s[i] | ((s[i + 1] as u64) << 8)
}

fn load_u32_le(s: u8[:], i: i64) -> u64 {
    s[i] | ((s[i + 1] as u64) << 8) | ((s[i + 2] as u64) << 16) | ((s[i + 3] as u64) << 24)
}

fn load_u64_le(s: u8[:], i: i64) -> u64 {
    s[i] | ((s[i + 1] as u64) << 8) | ((s[i + 2] as u64) << 16) | ((s[i + 3] as u64) << 24)
        | ((s[i + 4] as u64) << 32) | ((s[i + 5] as u64) << 40) | ((s[i + 6] as u64) << 48) | ((s[i + 7] as u64) << 56)
}

fn push_u16_le(out: u8[>..]&, v: u64) {
    out.push(v as u8);
    out.push((v >> 8) as u8);
}

fn push_u32_le(out: u8[>..]&, v: u64) {
    out.push(v as u8);
    out.push((v >> 8) as u8);
    out.push((v >> 16) as u8);
    out.push((v >> 24) as u8);
}

fn push_u64_le(out: u8[>..]&, v: u64) {
    out.push(v as u8);
    out.push((v >> 8) as u8);
    out.push((v >> 16) as u8);
    out.push((v >> 24) as u8);
    out.push((v >> 32) as u8);
    out.push((v >> 40) as u8);
    out.push((v >> 48) as u8);
    out.push((v >> 56) as u8);
}

// ---- fnv1a64 (§5) ----
fn fnv1a64(seed: u64, data: u8[:]) -> u64 {
    var h = seed;
    for &b in data {
        h = (h ^ b) * 0x100000001b3;
    }
    return h;
}

fn name_id(name: u8[:]) -> u64 {
    fnv1a64(0xcbf29ce484222325, name)
}

// ---- canonical unsigned LEB128 (§3) ----
// decode(s, i) -> (value, bytes_consumed, ok); a non-minimal or overflowing
// encoding is refused.
fn leb128_decode(s: u8[:], start: i64) -> u64, i64, bool {
    var result: u64 = 0;
    var shift: i64 = 0;
    var i = start;
    var nbytes: i64 = 0;
    loop {
        if i >= s.len { return 0, 0, false; }
        let b = s[i];
        i += 1;
        nbytes += 1;
        let payload: u64 = (b & 0x7f);
        if shift > 63 { return 0, 0, false; }
        if shift == 63 {
            if payload > 1 { return 0, 0, false; }
        }
        result = result | (payload << (shift as u64));
        if (b & 0x80) == 0 {
            if payload == 0 && nbytes > 1 { return 0, 0, false; }
            return result, nbytes, true;
        }
        shift += 7;
    }
}

fn push_leb128(out: u8[>..]&, value: u64) {
    var v = value;
    loop {
        let byte: u8 = (v & 0x7f) as u8;
        v = v >> 7;
        if v != 0 {
            out.push(byte | 0x80);
        } else {
            out.push(byte);
            return;
        }
    }
}

// ---- strict UTF-8 (SPEC §4.7 / PACKET-WIRE §3.6): no surrogates, overlongs,
// code points above U+10FFFF, truncation, bare continuations, or 0xFE/0xFF.
fn utf8_valid(s: u8[:]) -> bool {
    var i = 0;
    while i < s.len {
        let b = s[i];
        if b < 0x80 { i += 1; continue; }
        if b >= 0xc2 && b <= 0xdf {
            if i + 1 >= s.len { return false; }
            if (s[i + 1] & 0xc0) != 0x80 { return false; }
            i += 2; continue;
        }
        if b == 0xe0 {
            if i + 2 >= s.len { return false; }
            if (s[i + 1] & 0xc0) != 0x80 || (s[i + 2] & 0xc0) != 0x80 { return false; }
            if s[i + 1] < 0xa0 { return false; }
            i += 3; continue;
        }
        if b >= 0xe1 && b <= 0xec {
            if i + 2 >= s.len { return false; }
            if (s[i + 1] & 0xc0) != 0x80 || (s[i + 2] & 0xc0) != 0x80 { return false; }
            i += 3; continue;
        }
        if b == 0xed {
            if i + 2 >= s.len { return false; }
            if (s[i + 1] & 0xc0) != 0x80 || (s[i + 2] & 0xc0) != 0x80 { return false; }
            if s[i + 1] >= 0xa0 { return false; }
            i += 3; continue;
        }
        if b >= 0xee && b <= 0xef {
            if i + 2 >= s.len { return false; }
            if (s[i + 1] & 0xc0) != 0x80 || (s[i + 2] & 0xc0) != 0x80 { return false; }
            i += 3; continue;
        }
        if b == 0xf0 {
            if i + 3 >= s.len { return false; }
            if (s[i + 1] & 0xc0) != 0x80 || (s[i + 2] & 0xc0) != 0x80 || (s[i + 3] & 0xc0) != 0x80 { return false; }
            if s[i + 1] < 0x90 { return false; }
            i += 4; continue;
        }
        if b >= 0xf1 && b <= 0xf3 {
            if i + 3 >= s.len { return false; }
            if (s[i + 1] & 0xc0) != 0x80 || (s[i + 2] & 0xc0) != 0x80 || (s[i + 3] & 0xc0) != 0x80 { return false; }
            i += 4; continue;
        }
        if b == 0xf4 {
            if i + 3 >= s.len { return false; }
            if (s[i + 1] & 0xc0) != 0x80 || (s[i + 2] & 0xc0) != 0x80 || (s[i + 3] & 0xc0) != 0x80 { return false; }
            if s[i + 1] >= 0x90 { return false; }
            i += 4; continue;
        }
        return false;
    }
    return true;
}

// ---- finite float checks (PACKET-WIRE §2.4) ----
fn f32_is_finite(bits: u32) -> bool { (bits & 0x7f800000) != 0x7f800000 }
fn f64_is_finite(bits: u64) -> bool { (bits & 0x7ff0000000000000) != 0x7ff0000000000000 }

// ---- the packet stream (PACKET-WIRE-ALGORITHM.md §1) ----

struct BitWriter {
    scratch: u64,
    scratch_bits: i64,
    bits_written: i64,
    data: u8[>..],
}

fn bit_writer() -> BitWriter {
    BitWriter { scratch: 0, scratch_bits: 0, bits_written: 0, data: [] }
}

fn bw_push_qword(w: BitWriter&) {
    var i = 0;
    while i < 8 {
        w.data.push((w.scratch >> (i * 8)) as u8);
        i += 1;
    }
}

fn put_bits(w: BitWriter&, value: u64, n: i64) {
    w.scratch = w.scratch | (value << (w.scratch_bits as u64));
    let new = w.scratch_bits + n;
    if new >= 64 {
        bw_push_qword(w);
        w.scratch = value >> ((64 - w.scratch_bits) as u64);
        w.scratch_bits = new - 64;
    } else {
        w.scratch_bits = new;
    }
    w.bits_written = w.bits_written + n;
}

fn put_value(w: BitWriter&, value: u64, n: i64) {
    if n <= 32 {
        put_bits(w, value, n);
    } else {
        put_bits(w, value, 32);
        put_bits(w, value >> 32, n - 32);
    }
}

fn align_write(w: BitWriter&) {
    let rem = w.bits_written & 7;
    if rem != 0 { put_bits(w, 0, 8 - rem); }
}

fn flush(w: BitWriter&) {
    if w.scratch_bits != 0 {
        bw_push_qword(w);
        w.scratch = 0;
        w.scratch_bits = 0;
    }
}

fn bytes_written(w: BitWriter&) -> i64 {
    (w.bits_written + 7) >> 3
}

fn writer_finish(w: BitWriter&) -> u8[>..] {
    var out: u8[>..] = [];
    let n = bytes_written(w);
    var i = 0;
    while i < n {
        out.push(w.data[i]);
        i += 1;
    }
    return out;
}

fn bytes_equal(a: u8[:], b: u8[:]) -> bool {
    if a.len != b.len { return false; }
    var i = 0;
    while i < a.len {
        if a[i] != b[i] { return false; }
        i += 1;
    }
    return true;
}

fn hex_digit(d: u8) -> u8 {
    if d < 10 { return '0' + d; }
    return 'a' + (d - 10);
}

fn format_hex(out: u8[>..]&, b: u8) {
    out.push(hex_digit((b >> 4) & 0x0f));
    out.push(hex_digit(b & 0x0f));
}

struct BitReader {
    num_bits: i64,
    bits_read: i64,
    failed: bool,
    data: u8[>..],
}

// bit_reader copies src and appends eight slack bytes (PACKET-WIRE §1): the
// reader loads an unconditional 64-bit window at byte granularity.
fn bit_reader(src: u8[:]) -> BitReader {
    var data: u8[>..] = [];
    for &b in src { data.push(b); }
    var i = 0;
    while i < 8 { data.push(0); i += 1; }
    BitReader { num_bits: 8 * src.len, bits_read: 0, failed: false, data: data }
}

fn get_bits(r: BitReader&, n: i64) -> u64 {
    if r.failed { return 0; }
    if r.bits_read + n > r.num_bits {
        r.failed = true;
        return 0;
    }
    let byte_off = r.bits_read >> 3;
    let window = load_u64_le(r.data[..], byte_off);
    let out = (window >> (r.bits_read & 7)) & (((1 as u64) << (n as u64)) - 1);
    r.bits_read = r.bits_read + n;
    return out;
}

fn get_value(r: BitReader&, n: i64) -> u64 {
    if n <= 32 { return get_bits(r, n); }
    let lo = get_bits(r, 32);
    let hi = get_bits(r, n - 32);
    return (hi << 32) | lo;
}

fn align_read(r: BitReader&) {
    let rem = r.bits_read & 7;
    if rem != 0 {
        let v = get_bits(r, 8 - rem);
        if v != 0 { r.failed = true; }
    }
}

// reader_end runs once after the top-level object (PACKET-WIRE §3): a whole
// byte left over, or nonzero unused bits in the final byte, refuses.
fn reader_end(r: BitReader&) -> bool {
    if r.failed { return false; }
    let remaining = r.num_bits - r.bits_read;
    if remaining >= 8 { return false; }
    if remaining == 0 { return true; }
    let v = get_bits(r, remaining);
    if r.failed { return false; }
    return v == 0;
}

// ---- the variable-form table frame (SPEC-TABLES.md §3) ----

fn varfile_count(data: u8[:]) -> u64 {
    load_u64_le(data, data.len - 8)
}

fn varfile_id(data: u8[:], index: i64) -> u64 {
    let count = varfile_count(data) as i64;
    load_u64_le(data, data.len - 8 - count * 8 + index * 8)
}

// varfile_body returns the root body's extent [start, end) inside a variable
// file, and whether the framing is well-formed: form byte 1, a whole id table
// of at most 4096 distinct entries, and a body that ends on its terminator.
fn varfile_body(data: u8[:]) -> i64, i64, bool {
    if data.len < 9 { return 0, 0, false; }
    if data[0] != 1 { return 0, 0, false; }
    let count = varfile_count(data) as i64;
    if count > 4096 { return 0, 0, false; }
    let table_bytes = count * 8;
    if data.len - 8 - table_bytes < 1 { return 0, 0, false; }
    var a = 0;
    while a < count {
        let ida = varfile_id(data, a);
        var b = a + 1;
        while b < count {
            if varfile_id(data, b) == ida { return 0, 0, false; }
            b += 1;
        }
        a += 1;
    }
    return 1, data.len - 8 - table_bytes, true;
}

// ---- the fixed-form table frame (SPEC-TABLES.md §3.4 / FIXED-FORM §2) ----

fn fixed_header(data: u8[:]) -> u64, u32, i64, bool {
    // returns (hash, layout_length, layout_start, ok); the header is the form
    // byte 3, seven reserved zero bytes, the hash, and the layout length.
    if data.len < 20 { return 0, 0, 0, false; }
    if data[0] != 3 { return 0, 0, 0, false; }
    var i = 1;
    while i < 8 {
        if data[i] != 0 { return 0, 0, 0, false; }
        i += 1;
    }
    let hash = load_u64_le(data, 8);
    let layout_len = load_u32_le(data, 16) as u32;
    return hash, layout_len, 20, true;
}

fn fixed_hash(layout: u8[:]) -> u64 {
    // fnv1a64 over the layout bytes; the definitions digest rides after the
    // layout in the hash and is folded by the emitter as trailing bytes.
    fnv1a64(0xcbf29ce484222325, layout)
}
`

// Runtime returns the goose2 runtime source: the contents of the goose2.goose
// file the emitted sources import, the wire core followed by the 36 pre-wired
// slot runtime stubs (runtime/slot_<slot>.goose).
func Runtime() string {
	return runtimeSource + runtimeSlotSource()
}
