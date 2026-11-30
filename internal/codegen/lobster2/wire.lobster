// wire.lobster — the clean-room schema wire runtime for the lobster2 target.
//
// This is the packet bit stream (docs/PACKET-WIRE-ALGORITHM.md §1) and the
// form-1 / form-3 table frame core (docs/SPEC-TABLES.md §3,
// docs/FIXED-FORM-ALGORITHM.md §1..§4), implemented from those pages alone.
//
// One rule throughout: reads face untrusted bytes and refuse; writes assume
// trusted data and refuse in every build (Lobster has no debug-only assert a
// release build would drop, so this port's write-side checks are always on).

// ---- the error classes (docs/SPEC-TABLES.md §4, §6.5) ----

enum wire_error:
    none
    refused
    invalid_value

class load_report:
    err:wire_error = none
    reason = ""
    bits = 0

def report_ok(bits) -> load_report:
    let r = load_report {}
    r.err = none
    r.bits = bits
    return r

def report_refused(reason) -> load_report:
    let r = load_report {}
    r.err = refused
    r.reason = reason
    return r

// ---- the packet bit stream: BitWriter / BitReader (PACKET-WIRE-ALGORITHM §1) ----

class bitwriter:
    data = ""
    scratch = 0
    scratch_bits = 0
    bits_written = 0
    word_index = 0

    // PUT_BITS: n in [1,32], value in [0, 2^n - 1] (masked).
    def put_bits(value, n):
        value = value & ((1 << n) - 1)
        scratch = scratch | (value << scratch_bits)
        let newb = scratch_bits + n
        if newb >= 64:
            data = write_int64_le(data, 8 * word_index, scratch)
            word_index = word_index + 1
            scratch = value >> (64 - scratch_bits)
            scratch_bits = newb - 64
        else:
            scratch_bits = newb
        bits_written = bits_written + n

    // PUT_VALUE: n in [1,64], low 32 bits first (§1.4).
    def put_value(value, n):
        if n <= 32:
            put_bits(value, n)
        else:
            put_bits(value & 0xffffffff, 32)
            put_bits((value >> 32) & ((1 << (n - 32)) - 1), n - 32)

    def align_write():
        let rem = bits_written % 8
        if rem != 0:
            put_bits(0, 8 - rem)

    def flush():
        if scratch_bits != 0:
            data = write_int64_le(data, 8 * word_index, scratch)
            scratch = 0
            scratch_bits = 0
            word_index = word_index + 1

    // finish() returns the packet bytes: CEIL8(bits_written), trailing bits zero.
    def finish() -> string:
        flush()
        return substring(data, 0, (bits_written + 7) >> 3)

class bitreader:
    data = ""
    num_bytes = 0
    bits_read = 0
    failed = false

    // GET_BITS: n in [1,32].
    def get_bits(n):
        if failed:
            return 0
        if bits_read + n > 8 * num_bytes:
            failed = true
            return 0
        let byte_index = bits_read >> 3
        let bit_index = bits_read & 7
        let avail = num_bytes - byte_index
        var w = 0
        if avail >= 8:
            w = read_uint64_le(data, byte_index)
        else:
            var i = 0
            while i < avail:
                w = w | (read_uint8_le(data, byte_index + i) << (8 * i))
                i = i + 1
        let out = (w >> bit_index) & ((1 << n) - 1)
        bits_read = bits_read + n
        return out

    // GET_VALUE: n in [1,64], low 32 bits first (§1.4).
    def get_value(n):
        if n <= 32:
            return get_bits(n)
        let lo = get_bits(32)
        let hi = get_bits(n - 32)
        return (hi << 32) | lo

    // ALIGN_READ: refuse nonzero padding (§1.2).
    def align_read():
        let rem = bits_read % 8
        if rem != 0:
            if get_bits(8 - rem) != 0:
                failed = true

    // end(): run once after the top-level object (PACKET-WIRE-ALGORITHM §3).
    def end() -> bool:
        let remaining = 8 * num_bytes - bits_read
        if remaining >= 8:
            failed = true
            return false
        if remaining == 0:
            return true
        if get_bits(remaining) != 0:
            failed = true
            return false
        return true

// ---- unsigned LEB128, canonical (docs/SPEC-TABLES.md §3) ----

// put_leb128 appends value (an unsigned 64-bit quantity) as canonical LEB128.
def put_leb128(w, value):
    while true:
        let b = value & 0x7f
        value = (value >> 7) & 0x01ffffffffffffff
        if value == 0:
            w.put_byte(b)
            return
        w.put_byte(b | 0x80)

// get_leb128 reads a canonical unsigned LEB128; refuses overflow, non-minimal
// encodings and a body that runs out of bytes. Returns (value, ok).
def get_leb128(r) -> int, bool:
    var result = 0
    var shift = 0
    var count = 0
    while true:
        let b = r.read_byte()
        if b < 0:
            r.failed = true
            return 0, false
        count = count + 1
        if count > 10:
            r.failed = true
            return 0, false
        let g = b & 0x7f
        if count == 10 and (g & 0x7e) != 0:
            r.failed = true
            return 0, false
        result = result | (g << shift)
        if (b & 0x80) == 0:
            if g == 0 and count > 1:
                r.failed = true
                return 0, false
            return result, true
        shift = shift + 7

// ---- FNV-1a 64, the wire id (docs/SPEC-TABLES.md §5) ----

def fnv1a64(s) -> int:
    var h = 0xcbf29ce484222325
    for s:
        h = h ^ _
        h = (h * 0x100000001b3) & 0xffffffffffffffff
    return h

// ---- strict UTF-8 (Unicode Table 3-7): refuses surrogates, overlong forms,
// code points above U+10FFFF, truncated sequences, bare continuations, FE/FF.

def utf8_ok(s) -> bool:
    let n = s.length
    var i = 0
    while i < n:
        let b0 = read_uint8_le(s, i)
        i = i + 1
        if b0 < 0x80:
            continue
        if b0 < 0xc2:
            return false
        if b0 < 0xe0:
            if i >= n: return false
            let b1 = read_uint8_le(s, i)
            i = i + 1
            if b1 < 0x80 or b1 > 0xbf: return false
            continue
        if b0 < 0xf0:
            if i + 1 >= n: return false
            let b1 = read_uint8_le(s, i)
            let b2 = read_uint8_le(s, i + 1)
            i = i + 2
            if b0 == 0xe0 and (b1 < 0xa0 or b1 > 0xbf): return false
            if b0 == 0xed and (b1 < 0x80 or b1 > 0x9f): return false
            if b0 != 0xe0 and b0 != 0xed and (b1 < 0x80 or b1 > 0xbf): return false
            if b2 < 0x80 or b2 > 0xbf: return false
            continue
        if b0 < 0xf5:
            if i + 2 >= n: return false
            let b1 = read_uint8_le(s, i)
            let b2 = read_uint8_le(s, i + 1)
            let b3 = read_uint8_le(s, i + 2)
            i = i + 3
            if b0 == 0xf0 and (b1 < 0x90 or b1 > 0xbf): return false
            if b0 == 0xf4 and (b1 < 0x80 or b1 > 0x8f): return false
            if b0 != 0xf0 and b0 != 0xf4 and (b1 < 0x80 or b1 > 0xbf): return false
            if b2 < 0x80 or b2 > 0xbf: return false
            if b3 < 0x80 or b3 > 0xbf: return false
            continue
        return false
    return true

// ---- a simple byte writer/reader over strings (form-1 body) ----

class bytewriter:
    data = ""

    def put_byte(b):
        data = write_int8_le(data, data.length, b)

    def put_bytes(s):
        data = write_substring(data, data.length, s, 0)

    def put_u64_le(v):
        data = write_int64_le(data, data.length, v)

    def put_le(v, width):
        if width == 1:
            data = write_int8_le(data, data.length, v)
        elif width == 2:
            data = write_int16_le(data, data.length, v)
        elif width == 4:
            data = write_int32_le(data, data.length, v)
        else:
            data = write_int64_le(data, data.length, v)

    def bytes() -> string:
        return data

class bytereader:
    data = ""
    pos = 0
    failed = false

    def read_byte() -> int:
        if failed or pos >= data.length:
            failed = true
            return -1
        let b = read_uint8_le(data, pos)
        pos = pos + 1
        return b

    def read_bytes(n) -> string:
        if failed or pos + n > data.length:
            failed = true
            return ""
        let s = substring(data, pos, n)
        pos = pos + n
        return s

    def read_u64_le() -> int:
        if failed or pos + 8 > data.length:
            failed = true
            return 0
        let v = read_uint64_le(data, pos)
        pos = pos + 8
        return v

    def read_le(width) -> int:
        if failed or pos + width > data.length:
            failed = true
            return 0
        var v = 0
        if width == 1:
            v = read_uint8_le(data, pos)
        elif width == 2:
            v = read_uint16_le(data, pos)
        elif width == 4:
            v = read_uint32_le(data, pos)
        else:
            v = read_uint64_le(data, pos)
        pos = pos + width
        return v

// ---- the id table and form-1 framing (docs/SPEC-TABLES.md §3) ----

// ids_distinct reports whether the entries are pairwise distinct.
def ids_distinct(ids) -> bool:
    var i = 0
    while i < ids.length:
        var j = i + 1
        while j < ids.length:
            if ids[i] == ids[j]:
                return false
            j = j + 1
        i = i + 1
    return true

// id_ref returns the 1-based reference for id, appending it to ids in
// first-use order when it is new (docs/SPEC-TABLES.md §3, first-use order).
def id_ref(ids, id) -> int:
    var i = 0
    while i < ids.length:
        if ids[i] == id:
            return i + 1
        i = i + 1
    ids.push(id)
    return ids.length

// form1_save writes a form-1 file: the form byte, the root body, then the id
// table — 8*count entry bytes, then the 8-byte little-endian entry count.
def form1_save(body, ids) -> string:
    let w = bytewriter {}
    w.put_byte(1)
    w.put_bytes(body)
    for ids:
        w.put_u64_le(_)
    w.put_u64_le(ids.length)
    return w.bytes()

// skip_payload advances the reader past a field payload of the given kind.
// The closed kind set's skippable members only; a kind this reader cannot skip
// is framing damage.
def skip_payload(r, kind) -> bool:
    if kind >= 1 and kind <= 11:
        let widths = [0, 1, 1, 2, 4, 8, 1, 2, 4, 8, 4, 8]
        if r.read_bytes(widths[kind]).length != widths[kind]:
            return false
        return true
    if kind >= 18 and kind <= 29:
        let widths = [16, 16, 1, 2, 4, 8, 16, 1, 2, 4, 8, 16]
        let n = widths[kind - 18]
        if r.read_bytes(n).length != n:
            return false
        return true
    if kind == 36:
        return r.read_bytes(8).length == 8
    if kind == 17 or kind == 30:
        let _, ok = get_leb128(r)
        return ok
    if kind == 12 or kind == 13 or kind == 14 or kind == 16 or kind == 32:
        let l, ok = get_leb128(r)
        if not ok: return false
        return r.read_bytes(l).length == l
    if kind == 15:
        let arm, ok = get_leb128(r)
        if not ok: return false
        if arm == 0: return true
        let k = r.read_byte()
        if k < 0: return false
        let l, ok2 = get_leb128(r)
        if not ok2: return false
        return r.read_bytes(l).length == l
    return false

// form1_load reads a form-1 file and reports ok, refused or invalid_value.
// It locates the id table from the end, resolves it once, and walks the body
// by reference and kind, refusing non-canonical references, a reference above
// the entry count, and any byte the terminator does not claim.
def form1_load(bytes) -> load_report:
    let n = bytes.length
    if n < 9:
        return report_refused("truncated")
    let form = read_uint8_le(bytes, 0)
    if form == 2:
        return report_refused("message_form_as_file")
    if form != 1:
        return report_refused("newer_form")
    let count = read_uint64_le(bytes, n - 8)
    if count > 4096:
        return report_refused("id_table_too_large")
    if 8 * count + 9 > n:
        return report_refused("id_table_overrun")
    var ids = [0]
    var i = 0
    while i < count:
        let id = read_uint64_le(bytes, n - 8 - 8 * count + 8 * i)
        ids.push(id)
        i = i + 1
    if not ids_distinct(ids):
        return report_refused("id_table_duplicate")
    let body_len = n - 8 - 8 * count - 1
    let r = bytereader { data: substring(bytes, 1, body_len) }
    while true:
        let ref, ok = get_leb128(r)
        if not ok:
            return report_refused("wire_damaged")
        if ref == 0:
            break
        if ref > count:
            return report_refused("wire_damaged")
        let kind = r.read_byte()
        if kind < 0:
            return report_refused("wire_damaged")
        if not skip_payload(r, kind):
            return report_refused("wire_damaged")
    if r.pos != body_len:
        return report_refused("wire_damaged")
    return report_ok(n)

// ---- form-3 framing (docs/SPEC-TABLES.md §3.4, docs/FIXED-FORM-ALGORITHM.md §2) ----

// form3_write_header writes the form-3 header: the form byte, seven reserved
// zero bytes, the layout hash, the layout's byte length and the layout.
def form3_write_header(hash, layout) -> string:
    let w = bytewriter {}
    w.put_byte(3)
    w.put_bytes("\x00\x00\x00\x00\x00\x00\x00")
    w.put_u64_le(hash)
    w.put_le(layout.length, 4)
    w.put_bytes(layout)
    return w.bytes()

// form3_empty_layout builds the layout of a table with no fields: one root
// entry at kind 13, size 0, no children, its id the fnv1a64 of the name.
def form3_empty_layout(name) -> string:
    let w = bytewriter {}
    w.put_le(1, 4)
    w.put_u64_le(fnv1a64(name))
    w.put_byte(13)
    w.put_le(0, 4)
    w.put_le(0, 4)
    return w.bytes()

// form3_open reads a form-3 header and validates it: the form byte is read
// first and answered by direction, the seven reserved bytes are held to zero,
// and the layout length is held inside the file.
def form3_open(bytes) -> load_report:
    let n = bytes.length
    if n < 1:
        return report_refused("truncated")
    let form = read_uint8_le(bytes, 0)
    if form == 1:
        return report_refused("previous_form")
    if form == 2:
        return report_refused("message_form_as_file")
    if form != 3:
        return report_refused("newer_form")
    if n < 20:
        return report_refused("truncated")
    var i = 1
    while i < 8:
        if read_uint8_le(bytes, i) != 0:
            return report_refused("reserved_not_zero")
        i = i + 1
    let layout_len = read_uint32_le(bytes, 16)
    if 20 + layout_len > n:
        return report_refused("layout_malformed")
    return report_ok(n)
