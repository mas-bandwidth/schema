// SchemaTables.swift — the table-wire frame headers (docs/SPEC-TABLES.md §3,
// §3.4). The foundation carries the frame of Form-1 (the variable form, form
// byte `1`: form byte, root body, id table) and Form-3 (the fixed form, form
// byte `3`: the 16-byte hash header, body at offset 16), so later table slots
// build on a frame whose bytes are already the spec's.

// SchemaFormBytes are the live form bytes (docs/SPEC-TABLES.md §3.4).
public enum SchemaFormBytes {
    public static let variable: UInt8 = 1
    public static let message: UInt8 = 2
    public static let fixed: UInt8 = 3
}

// FormOne is the variable form's frame (docs/SPEC-TABLES.md §3): the form
// byte `1`, then the root body ending at its own zero reference, then the id
// table — every id the body used, once each, as eight little-endian bytes,
// followed by the entry count as eight little-endian bytes. A conforming
// reader refuses a file that is empty, a form byte that is not `1`, an id
// table it cannot locate, or bytes between the root's terminator and the
// table's first entry.
public enum FormOne {
    public static func save(body: [UInt8], ids: [UInt64]) -> [UInt8] {
        var out: [UInt8] = [SchemaFormBytes.variable]
        out.append(contentsOf: body)
        for id in ids {
            putLE64(id, &out)
        }
        putLE64(UInt64(ids.count), &out)
        return out
    }

    public static func load(_ bytes: [UInt8]) throws -> (body: [UInt8], ids: [UInt64]) {
        guard !bytes.isEmpty else { throw SchemaRefused("empty_buffer") }
        guard bytes[0] == SchemaFormBytes.variable else { throw SchemaRefused("newer_form") }
        guard bytes.count >= 9 else { throw SchemaRefused("id_table_truncated") }
        let count = le64(bytes, bytes.count - 8)
        let tableBytes = 8 * Int(count)
        let tableStart = bytes.count - 8 - tableBytes
        guard tableStart >= 1 else { throw SchemaRefused("id_table_past_front") }
        // The root body ends at its own zero reference, exactly at tableStart.
        var bodyEnd = -1
        for i in 1..<tableStart {
            if bytes[i] == 0 {
                bodyEnd = i + 1
                break
            }
        }
        guard bodyEnd == tableStart else { throw SchemaRefused("bytes_between_body_and_table") }
        var ids: [UInt64] = []
        ids.reserveCapacity(Int(count))
        for k in 0..<Int(count) {
            ids.append(le64(bytes, tableStart + 8 * k))
        }
        return ([UInt8](bytes[1..<tableStart]), ids)
    }

    private static func putLE64(_ v: UInt64, _ out: inout [UInt8]) {
        for i in 0..<8 {
            out.append(UInt8(truncatingIfNeeded: v >> UInt64(8 * i)))
        }
    }

    private static func le64(_ bytes: [UInt8], _ at: Int) -> UInt64 {
        var v: UInt64 = 0
        for i in 0..<8 {
            v |= UInt64(bytes[at + i]) << UInt64(8 * i)
        }
        return v
    }
}

// FormThree is the fixed form's header (docs/SPEC-TABLES.md §3.4, THE FIRST
// BYTE): the form byte `3`, seven reserved bytes written zero, then the
// eight-byte layout hash little-endian, the body at offset 16. A reader
// refuses a nonzero reserved byte by name.
public enum FormThree {
    public static let headerBytes = 16

    public static func header(hash: UInt64) -> [UInt8] {
        var out: [UInt8] = [SchemaFormBytes.fixed]
        out.append(contentsOf: [UInt8](repeating: 0, count: 7))
        for i in 0..<8 {
            out.append(UInt8(truncatingIfNeeded: hash >> UInt64(8 * i)))
        }
        return out
    }

    public static func readHash(_ bytes: [UInt8]) throws -> UInt64 {
        guard bytes.count >= headerBytes else { throw SchemaRefused("header_truncated") }
        guard bytes[0] == SchemaFormBytes.fixed else { throw SchemaRefused("newer_form") }
        for i in 1..<8 {
            if bytes[i] != 0 { throw SchemaRefused("reserved_not_zero") }
        }
        var v: UInt64 = 0
        for i in 0..<8 {
            v |= UInt64(bytes[8 + i]) << UInt64(8 * i)
        }
        return v
    }
}
