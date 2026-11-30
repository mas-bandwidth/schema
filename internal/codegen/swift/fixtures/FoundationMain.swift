// main.swift — the Swift runtime's own oracle tests, compiled and run by the
// Go test (foundation_test.go) as a plain executable: swiftc the runtime and
// this file together, run it, and a nonzero exit is a failed proof. It proves
// the runtime against testdata/wire and the packet/table frame headers
// (docs/PACKET-WIRE-ALGORITHM.md §6; docs/SPEC-TABLES.md §3).

import Foundation

var failures = 0

func check(_ cond: Bool, _ msg: String) {
    if !cond {
        print("FAIL: \(msg)")
        failures += 1
    }
}

func checkThrows(_ msg: String, _ body: () throws -> Void) {
    do {
        try body()
        print("FAIL: \(msg) (expected a refusal)")
        failures += 1
    } catch {
    }
}

func checkNoThrow(_ msg: String, _ body: () throws -> Void) {
    do {
        try body()
    } catch {
        print("FAIL: \(msg) (unexpected refusal: \(error))")
        failures += 1
    }
}

let packageRoot = URL(fileURLWithPath: #filePath).deletingLastPathComponent()

func fixture(_ path: String) -> [UInt8] {
    return [UInt8](try! Data(contentsOf: packageRoot.appendingPathComponent(path)))
}

func bitsFile(_ path: String) -> Int {
    let s = String(data: Data(fixture(path)), encoding: .ascii)!
    return Int(s.trimmingCharacters(in: .whitespacesAndNewlines))!
}

// The oracle: probebits.bin is the canonical packet golden for ProbeBits —
// small bits(9), boundary bits(33), wide bits(64), sensor uint32, nonce
// uint64 — 202 logical bits. Read it back and re-encode it byte for byte.
do {
    let bytes = fixture("testdata/wire/probebits.bin")
    let wantBits = bitsFile("testdata/wire/probebits.bits")
    var r = BitReader(bytes)
    let small = try r.getValue(9)
    let boundary = try r.getValue(33)
    let wide = try r.getValue(64)
    let sensor = try r.getValue(32)
    let nonce = try r.getValue(64)
    let bits = r.bitsRead
    check(bits == wantBits, "probebits read \(bits) bits, want \(wantBits)")
    checkNoThrow("probebits finish") { try r.finish() }

    var w = BitWriter(capacity: 64)
    w.putValue(small, 9)
    w.putValue(boundary, 33)
    w.putValue(wide, 64)
    w.putValue(sensor, 32)
    w.putValue(nonce, 64)
    check(w.bytes() == bytes, "probebits re-encode is not byte-identical")
} catch {
    check(false, "probebits oracle threw: \(error)")
}

// Packet end: exact.bin (value 3, three bits, no other bits) is accepted;
// trailing.bin (a whole byte left) and padding.bin (the final byte's five
// unused bits set) are refused.
do {
    let exact = fixture("testdata/wire/packet-end/exact.bin")
    let wantBits = bitsFile("testdata/wire/packet-end/exact.bits")
    var r = BitReader(exact)
    check(try r.getBits(3) == 3, "packet-end exact value is not 3")
    check(r.bitsRead == wantBits, "packet-end exact read \(r.bitsRead) bits, want \(wantBits)")
    checkNoThrow("packet-end exact finish") { try r.finish() }
} catch {
    check(false, "packet-end exact threw: \(error)")
}

do {
    let padding = fixture("testdata/wire/packet-end/padding.bin")
    var r = BitReader(padding)
    check(try r.getBits(3) == 3, "packet-end padding value is not 3")
    checkThrows("packet-end padding (nonzero unused bits)") { try r.finish() }
} catch {
    check(false, "packet-end padding threw early: \(error)")
}

do {
    let trailing = fixture("testdata/wire/packet-end/trailing.bin")
    var r = BitReader(trailing)
    check(try r.getBits(3) == 3, "packet-end trailing value is not 3")
    checkThrows("packet-end trailing (a whole byte left)") { try r.finish() }
} catch {
    check(false, "packet-end trailing threw early: \(error)")
}

// align: zero padding is accepted, nonzero padding is refused. 0xAD =
// 0b10101101: three value bits (101) then nonzero padding.
do {
    var r = BitReader([0xAD])
    check(try r.getBits(3) == 5, "align probe value is not 5")
    checkThrows("align nonzero padding") { try r.align() }
} catch {
    check(false, "align probe threw early: \(error)")
}

do {
    var w = BitWriter(capacity: 8)
    w.putBits(5, 3)
    w.align()
    w.putBits(0xAB, 8)
    check(w.bytes() == [0x05, 0xAB], "align zero-padding bytes are wrong")
    var r = BitReader([0x05, 0xAB])
    check(try r.getBits(3) == 5, "align round-trip value is not 5")
    checkNoThrow("align round-trip align") { try r.align() }
    check(try r.getValue(8) == 0xAB, "align round-trip byte is not 0xAB")
    checkNoThrow("align round-trip finish") { try r.finish() }
} catch {
    check(false, "align zero-padding threw: \(error)")
}

// canonical unsigned LEB128 (docs/SPEC-TABLES.md §3).
do {
    func leb(_ v: UInt64) -> [UInt8] {
        var out: [UInt8] = []
        SchemaLeb.put(v, &out)
        return out
    }
    check(leb(0) == [0x00], "leb(0) is not [0x00]")
    check(leb(127) == [0x7F], "leb(127) is not [0x7F]")
    check(leb(128) == [0x80, 0x01], "leb(128) is not [0x80, 0x01]")
    check(leb(300) == [0xAC, 0x02], "leb(300) is not [0xAC, 0x02]")
    for v: UInt64 in [0, 1, 127, 128, 300, 16_384, 0xFFFF_FFFF_FFFF_FFFF] {
        var b: [UInt8] = []
        SchemaLeb.put(v, &b)
        var pos = 0
        let got = try SchemaLeb.get(b, &pos, b.count)
        check(got == v && pos == b.count, "leb round-trip of \(v) failed")
    }
} catch {
    check(false, "leb round-trip threw: \(error)")
}

// LEB128 negative cases: non-minimal zero, a tenth byte above the 64th value
// bit, and a continuation with no terminator.
do {
    var p = 0
    checkThrows("leb non-minimal (0x80 0x00)") { _ = try SchemaLeb.get([0x80, 0x00], &p, 2) }
    var q = 0
    let overflow: [UInt8] = Array(repeating: 0x80, count: 9) + [0x02]
    checkThrows("leb tenth byte above 64 bits") { _ = try SchemaLeb.get(overflow, &q, 10) }
    var r = 0
    checkThrows("leb truncated continuation") { _ = try SchemaLeb.get([0x80], &r, 1) }
}

// strict UTF-8 (Unicode Table 3-7): lone surrogates, overlong forms, code
// points above U+10FFFF, bare continuations, truncation and 0xFE/0xFF refuse.
check(schemaValidUTF8(Array("hello".utf8)), "ascii text refused")
check(schemaValidUTF8(Array("héllo".utf8)), "valid two-byte text refused")
check(!schemaValidUTF8([0xED, 0xA0, 0x80]), "lone surrogate U+D800 accepted")
check(!schemaValidUTF8([0xED, 0xBF, 0xBF]), "lone surrogate U+DFFF accepted")
check(!schemaValidUTF8([0xC0, 0x80]), "overlong NUL accepted")
check(!schemaValidUTF8([0xE0, 0x80, 0x80]), "overlong three-byte accepted")
check(!schemaValidUTF8([0xF4, 0x90, 0x80, 0x80]), "code point above U+10FFFF accepted")
check(!schemaValidUTF8([0x80]), "bare continuation accepted")
check(!schemaValidUTF8([0xE2, 0x82]), "truncated sequence accepted")
check(!schemaValidUTF8([0xFE]), "0xFE accepted")
check(!schemaValidUTF8([0xFF]), "0xFF accepted")

// finite-float checks: the raw IEEE-754 pattern of a NaN or infinity refuses.
check(schemaFiniteFloat32(Float(1.5).bitPattern), "finite f32 refused")
check(!schemaFiniteFloat32(Float.nan.bitPattern), "NaN f32 accepted")
check(!schemaFiniteFloat32(Float.infinity.bitPattern), "infinity f32 accepted")
check(schemaFiniteFloat64(Double(1.5).bitPattern), "finite f64 refused")
check(!schemaFiniteFloat64(Double.nan.bitPattern), "NaN f64 accepted")

// an empty packet (zero bits) and a scalar packet (bool + bare uint8..uint64)
// round-trip.
do {
    var w0 = BitWriter(capacity: 8)
    check(w0.bytes().isEmpty, "empty packet is not empty")
    var r0 = BitReader([])
    checkNoThrow("empty packet finish") { try r0.finish() }

    var w = BitWriter(capacity: 64)
    w.putBits(1, 1)
    w.putValue(0xAB, 8)
    w.putValue(0x1234, 16)
    w.putValue(0x1234_5678, 32)
    w.putValue(0x0102_0304_0506_0708, 64)
    let out = w.bytes()
    var r = BitReader(out)
    check(try r.getBits(1) == 1, "scalar bool round-trip")
    check(try r.getValue(8) == 0xAB, "scalar uint8 round-trip")
    check(try r.getValue(16) == 0x1234, "scalar uint16 round-trip")
    check(try r.getValue(32) == 0x1234_5678, "scalar uint32 round-trip")
    check(try r.getValue(64) == 0x0102_0304_0506_0708, "scalar uint64 round-trip")
    checkNoThrow("scalar packet finish") { try r.finish() }
} catch {
    check(false, "packet round-trip threw: \(error)")
}

// the native Int128/UInt128 32-bit group helpers, low group first.
do {
    var w = BitWriter(capacity: 40)
    w.putGroups32(0x0000_0001_2345_6789_ABCD_EF01_2345_6789, 128)
    let out = w.bytes()
    var r = BitReader(out)
    let v = try r.getGroups32(128)
    check(v == 0x0000_0001_2345_6789_ABCD_EF01_2345_6789, "128-bit group round-trip")
    checkNoThrow("128-bit finish") { try r.finish() }
} catch {
    check(false, "128-bit group round-trip threw: \(error)")
}

// an empty Form-1 table round-trip: form byte 1, root body (its zero
// reference), id table (zero entries, eight-byte count).
do {
    let empty = FormOne.save(body: [0], ids: [])
    check(empty == [0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00], "empty Form-1 bytes are wrong")
    let (body, ids) = try FormOne.load(empty)
    check(body == [0], "empty Form-1 body is not its terminator")
    check(ids.isEmpty, "empty Form-1 ids is not empty")
} catch {
    check(false, "empty Form-1 round-trip threw: \(error)")
}

do {
    checkThrows("Form-1 empty buffer") { _ = try FormOne.load([]) }
    checkThrows("Form-1 wrong form byte") { _ = try FormOne.load([0x03, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00]) }
    checkThrows("Form-1 byte between body and id table") { _ = try FormOne.load([0x01, 0x00, 0xAB, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00]) }
}

// the Form-3 frame header: form byte 3, seven reserved zero bytes, eight-byte
// hash little-endian.
do {
    let hdr = FormThree.header(hash: 0xDEAD_BEEF)
    check(try FormThree.readHash(hdr) == 0xDEAD_BEEF, "Form-3 hash round-trip")
    var bad = hdr
    bad[3] = 1
    checkThrows("Form-3 nonzero reserved byte") { _ = try FormThree.readHash(bad) }
} catch {
    check(false, "Form-3 header threw: \(error)")
}

if failures > 0 {
    print("\(failures) FAILURES")
    exit(1)
}
print("PASS")
