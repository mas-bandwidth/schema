// SchemaRuntime.swift — the schema packet-wire runtime
// (docs/PACKET-WIRE-ALGORITHM.md). Emitted verbatim into every generated
// Swift unit under Sources/SchemaGen/. The packet wire is LSB-first over a
// byte buffer; every integer wider than one byte is little-endian, and the
// reader validates everything it meets (SPEC.md §5).

// SchemaRefused is a READ refusal: the input does not decode. reason is the
// refusal's name, a diagnostic never compared across languages.
public struct SchemaRefused: Error, CustomStringConvertible {
    public let reason: String
    public init(_ reason: String) {
        self.reason = reason
    }
    public var description: String {
        return reason
    }
}

// SchemaInvalidValue is a WRITE refusal: a value outside its field's contract,
// refused before a byte is written. path names the field and rule the rule.
public struct SchemaInvalidValue: Error, CustomStringConvertible {
    public let path: String
    public let rule: String
    public init(path: String, rule: String) {
        self.path = path
        self.rule = rule
    }
    public var description: String {
        return "\(path): \(rule)"
    }
}

// LoadReport is the optional table-load counters, written on success only.
public final class LoadReport {
    public var unknown = 0
    public var widened = 0
    public var retained = 0
    public var retainLost = 0
    public var refused = false
    public var reason = ""
    public init() {}
    public func reset() {
        unknown = 0
        widened = 0
        retained = 0
        retainLost = 0
        refused = false
        reason = ""
    }
}

// schemaFiniteFloat32 / schemaFiniteFloat64 test the raw IEEE-754 bit pattern:
// a NaN or an infinity is refused before the field is written (SPEC.md §4.3).
public func schemaFiniteFloat32(_ bits: UInt32) -> Bool {
    return Float(bitPattern: bits).isFinite
}

public func schemaFiniteFloat64(_ bits: UInt64) -> Bool {
    return Double(bitPattern: bits).isFinite
}

// schemaValidUTF8 is the strict Unicode Table 3-7 check over the first count
// bytes: well-formed UTF-8 with no overlong form, no surrogate encoded in
// UTF-8, no code point above U+10FFFF, no bare continuation, and no 0xFE/0xFF.
// Lone surrogates (ED A0 80 .. ED BF BF) refuse.
public func schemaValidUTF8(_ bytes: [UInt8], _ count: Int) -> Bool {
    var i = 0
    while i < count {
        let b0 = bytes[i]
        if b0 <= 0x7F {
            i += 1
            continue
        }
        if b0 >= 0xC2 && b0 <= 0xDF {
            guard i + 1 < count else { return false }
            let b1 = bytes[i + 1]
            guard b1 >= 0x80 && b1 <= 0xBF else { return false }
            i += 2
            continue
        }
        if b0 == 0xE0 {
            guard i + 2 < count else { return false }
            let b1 = bytes[i + 1], b2 = bytes[i + 2]
            guard b1 >= 0xA0 && b1 <= 0xBF, b2 >= 0x80 && b2 <= 0xBF else { return false }
            i += 3
            continue
        }
        if b0 >= 0xE1 && b0 <= 0xEC {
            guard i + 2 < count else { return false }
            let b1 = bytes[i + 1], b2 = bytes[i + 2]
            guard b1 >= 0x80 && b1 <= 0xBF, b2 >= 0x80 && b2 <= 0xBF else { return false }
            i += 3
            continue
        }
        if b0 == 0xED {
            guard i + 2 < count else { return false }
            let b1 = bytes[i + 1], b2 = bytes[i + 2]
            // ED 80..9F is U+D000..U+D7FF; ED A0..BF is a lone surrogate.
            guard b1 >= 0x80 && b1 <= 0x9F, b2 >= 0x80 && b2 <= 0xBF else { return false }
            i += 3
            continue
        }
        if b0 >= 0xEE && b0 <= 0xEF {
            guard i + 2 < count else { return false }
            let b1 = bytes[i + 1], b2 = bytes[i + 2]
            guard b1 >= 0x80 && b1 <= 0xBF, b2 >= 0x80 && b2 <= 0xBF else { return false }
            i += 3
            continue
        }
        if b0 == 0xF0 {
            guard i + 3 < count else { return false }
            let b1 = bytes[i + 1], b2 = bytes[i + 2], b3 = bytes[i + 3]
            guard b1 >= 0x90 && b1 <= 0xBF, b2 >= 0x80 && b2 <= 0xBF, b3 >= 0x80 && b3 <= 0xBF else { return false }
            i += 4
            continue
        }
        if b0 >= 0xF1 && b0 <= 0xF3 {
            guard i + 3 < count else { return false }
            let b1 = bytes[i + 1], b2 = bytes[i + 2], b3 = bytes[i + 3]
            guard b1 >= 0x80 && b1 <= 0xBF, b2 >= 0x80 && b2 <= 0xBF, b3 >= 0x80 && b3 <= 0xBF else { return false }
            i += 4
            continue
        }
        if b0 == 0xF4 {
            guard i + 3 < count else { return false }
            let b1 = bytes[i + 1], b2 = bytes[i + 2], b3 = bytes[i + 3]
            guard b1 >= 0x80 && b1 <= 0x8F, b2 >= 0x80 && b2 <= 0xBF, b3 >= 0x80 && b3 <= 0xBF else { return false }
            i += 4
            continue
        }
        return false
    }
    return true
}

public func schemaValidUTF8(_ bytes: [UInt8]) -> Bool {
    return schemaValidUTF8(bytes, bytes.count)
}

// SchemaLeb is the one canonical unsigned LEB128 shape (docs/SPEC-TABLES.md
// §3): seven value bits a byte, the lowest group first, high bit set on every
// byte but the last, 64 bits of capability. A non-minimal encoding — a
// redundant continuation, a tenth byte above the 64th value bit, or a run off
// the end of the buffer — is malformed.
public enum SchemaLeb {
    public static func put(_ value: UInt64, _ out: inout [UInt8]) {
        var v = value
        while v >= 0x80 {
            out.append(UInt8(truncatingIfNeeded: v) | 0x80)
            v >>= 7
        }
        out.append(UInt8(truncatingIfNeeded: v))
    }

    public static func get(_ bytes: [UInt8], _ pos: inout Int, _ end: Int) throws -> UInt64 {
        var value: UInt64 = 0
        var shift: UInt64 = 0
        var i = 0
        while true {
            guard pos < end, i < 10 else { throw SchemaRefused("leb128_past_end") }
            let b = bytes[pos]
            pos += 1
            if i == 9 && b > 1 { throw SchemaRefused("leb128_past_64_bits") }
            value |= UInt64(b & 0x7F) << shift
            if b & 0x80 == 0 {
                if i > 0 && b == 0 { throw SchemaRefused("leb128_non_minimal") }
                return value
            }
            shift += 7
            i += 1
        }
    }
}

// BitWriter is the LSB-first write stream (docs/PACKET-WIRE-ALGORITHM.md §1).
// The buffer is a multiple of 8 bytes; scratch packs bits low to high and
// flushes whole little-endian qwords.
public struct BitWriter {
    public private(set) var data: [UInt8]
    private var scratch: UInt64 = 0
    private var scratchBits: Int = 0
    public private(set) var bitsWritten: Int = 0
    private var wordIndex: Int = 0

    public init(capacity: Int) {
        precondition(capacity > 0 && capacity % 8 == 0, "BitWriter capacity is a multiple of 8 bytes")
        data = [UInt8](repeating: 0, count: capacity)
    }

    public mutating func putBits(_ value: UInt64, _ n: Int) {
        precondition(n >= 1 && n <= 32, "putBits: n in [1,32]")
        precondition(value >> UInt64(n) == 0, "putBits: value fits in n bits")
        precondition(bitsWritten + n <= 8 * data.count, "putBits: buffer overrun")
        scratch |= value << UInt64(scratchBits)
        let new = scratchBits + n
        if new >= 64 {
            storeLE(scratch, at: wordIndex)
            wordIndex += 1
            scratch = value >> UInt64(64 - scratchBits)
            scratchBits = new - 64
        } else {
            scratchBits = new
        }
        bitsWritten += n
    }

    public mutating func putValue(_ value: UInt64, _ n: Int) {
        precondition(n >= 1 && n <= 64, "putValue: n in [1,64]")
        if n <= 32 {
            putBits(value, n)
        } else {
            putBits(value & 0xFFFF_FFFF, 32)
            putBits(value >> 32, n - 32)
        }
    }

    public mutating func putGroups32(_ value: UInt128, _ n: Int) {
        precondition(n >= 1 && n <= 128, "putGroups32: n in [1,128]")
        var remaining = n
        var shift = 0
        while remaining > 0 {
            let bits = remaining >= 32 ? 32 : remaining
            let group = UInt64(truncatingIfNeeded: (value >> shift) & 0xFFFF_FFFF)
            putBits(group, bits)
            shift += 32
            remaining -= bits
        }
    }

    public mutating func align() {
        let rem = bitsWritten % 8
        if rem != 0 {
            putBits(0, 8 - rem)
        }
    }

    public mutating func flush() {
        if scratchBits != 0 {
            storeLE(scratch, at: wordIndex)
            scratch = 0
            scratchBits = 0
            wordIndex += 1
        }
    }

    public func byteCount() -> Int {
        return (bitsWritten + 7) / 8
    }

    public mutating func bytes() -> [UInt8] {
        flush()
        return [UInt8](data.prefix(byteCount()))
    }

    private mutating func storeLE(_ value: UInt64, at index: Int) {
        let base = index * 8
        for i in 0..<8 {
            data[base + i] = UInt8(truncatingIfNeeded: value >> UInt64(8 * i))
        }
    }
}

// BitReader is the LSB-first read stream. The allocation extends at least 8
// bytes past numBytes, so the unconditional 64-bit window never reads past the
// buffer; a failure poisons the cursor so every later read refuses.
public struct BitReader {
    private let data: [UInt8]
    private let numBytes: Int
    public private(set) var bitsRead: Int = 0
    private var poisoned = false

    public init(_ bytes: [UInt8], numBytes: Int) {
        self.numBytes = numBytes
        var d = bytes
        if d.count < numBytes + 8 {
            d.append(contentsOf: [UInt8](repeating: 0, count: numBytes + 8 - d.count))
        }
        data = d
    }

    public init(_ bytes: [UInt8]) {
        self.init(bytes, numBytes: bytes.count)
    }

    private mutating func fail() -> SchemaRefused {
        poisoned = true
        bitsRead = 8 * numBytes + 1
        return SchemaRefused("past_end")
    }

    public mutating func getBits(_ n: Int) throws -> UInt32 {
        precondition(n >= 1 && n <= 32, "getBits: n in [1,32]")
        if poisoned || bitsRead + n > 8 * numBytes {
            throw fail()
        }
        let window = loadLE64(bitsRead >> 3)
        let out = UInt32(truncatingIfNeeded: (window >> UInt64(bitsRead & 7)) & ((UInt64(1) << UInt64(n)) - 1))
        bitsRead += n
        return out
    }

    public mutating func getValue(_ n: Int) throws -> UInt64 {
        precondition(n >= 1 && n <= 64, "getValue: n in [1,64]")
        if n <= 32 {
            return UInt64(try getBits(n))
        }
        let lo = try getBits(32)
        let hi = try getBits(n - 32)
        return (UInt64(hi) << 32) | UInt64(lo)
    }

    public mutating func getGroups32(_ n: Int) throws -> UInt128 {
        precondition(n >= 1 && n <= 128, "getGroups32: n in [1,128]")
        var value: UInt128 = 0
        var remaining = n
        var shift = 0
        while remaining > 0 {
            let bits = remaining >= 32 ? 32 : remaining
            let group = UInt128(try getBits(bits))
            value |= group << shift
            shift += 32
            remaining -= bits
        }
        return value
    }

    public mutating func align() throws {
        let rem = bitsRead % 8
        if rem != 0 {
            let v = try getBits(8 - rem)
            if v != 0 { throw SchemaRefused("padding_not_zero") }
        }
    }

    // finish is the packet END check (docs/PACKET-WIRE-ALGORITHM.md §3): a
    // whole byte left after the object refuses, and a final byte whose unused
    // bits are nonzero refuses.
    public mutating func finish() throws {
        let remaining = 8 * numBytes - bitsRead
        if remaining >= 8 { throw SchemaRefused("trailing_bytes") }
        if remaining == 0 { return }
        if try getBits(remaining) != 0 { throw SchemaRefused("padding_not_zero") }
    }

    private func loadLE64(_ at: Int) -> UInt64 {
        var v: UInt64 = 0
        for i in 0..<8 {
            v |= UInt64(data[at + i]) << UInt64(8 * i)
        }
        return v
    }
}
