//! Runtime slot t16-table-64bit-id-vocab: the table wire's 64-bit id
//! vocabulary (docs/SPEC-TABLES.md §3). Ids are full fnv1a64 values resolved
//! only through the id table; a reader never truncates one to 32 bits.

const std = @import("std");

pub const slot = "t16-table-64bit-id-vocab";

/// The id table's maximum entry count (docs/SPEC-TABLES.md §3): a reader
/// refuses any table whose count exceeds it before reading a single id.
pub const max_ids: u64 = 4096;

pub const Error = error{ Refused };

/// fnv1a64 over `s` (docs/SPEC-TABLES.md §5): the full 64-bit id a name carries.
pub fn fnv1a64(s: []const u8) u64 {
    var h: u64 = 0xcbf29ce484222325;
    for (s) |b| {
        h ^= b;
        h *%= 0x100000001b3;
    }
    return h;
}

/// Encodes the id table: `ids.len` fixed little-endian u64 entries followed by
/// the entry count as a fixed little-endian u64 (docs/SPEC-TABLES.md §3), and
/// returns the bytes written. `out` must hold `8*(ids.len+1)` bytes.
pub fn encode(ids: []const u64, out: []u8) Error!usize {
    const needed = (ids.len + 1) * 8;
    if (out.len < needed) return error.Refused;
    for (ids, 0..) |id, i| {
        std.mem.writeInt(u64, out[i * 8 ..][0..8], id, .little);
    }
    std.mem.writeInt(u64, out[ids.len * 8 ..][0..8], @intCast(ids.len), .little);
    return needed;
}

/// Decodes an id table into `out`, returning the entries. Refuses a buffer that
/// cannot hold its own count, a count past [max_ids], or an entry run past the
/// front of the buffer.
pub fn decode(bytes: []const u8, out: []u64) Error![]u64 {
    if (bytes.len < 8) return error.Refused;
    var count_buf: [8]u8 = undefined;
    @memcpy(count_buf[0..], bytes[bytes.len - 8 ..][0..8]);
    const count = std.mem.readInt(u64, &count_buf, .little);
    if (count > max_ids) return error.Refused;
    const n: usize = @intCast(count);
    if (n * 8 + 8 > bytes.len) return error.Refused;
    if (n > out.len) return error.Refused;
    const entries = bytes[bytes.len - 8 - n * 8 .. bytes.len - 8];
    for (0..n) |i| {
        var e: [8]u8 = undefined;
        @memcpy(e[0..], entries[i * 8 ..][0..8]);
        out[i] = std.mem.readInt(u64, &e, .little);
    }
    return out[0..n];
}

/// Resolves a full 64-bit id to its slot index, comparing the WHOLE id. An id
/// that collides with a present id only in its low 32 bits is not a match.
pub fn resolve(ids: []const u64, id: u64) ?usize {
    for (ids, 0..) |v, i| {
        if (v == id) return i;
    }
    return null;
}

/// Strictly resolves an id, refusing any id the vocabulary does not carry.
pub fn mustResolve(ids: []const u64, id: u64) Error!usize {
    return resolve(ids, id) orelse error.Refused;
}

/// Resolves a 1-based reference to its id, refusing a reference past the end.
pub fn refAt(ids: []const u64, ref: usize) Error!u64 {
    if (ref == 0 or ref > ids.len) return error.Refused;
    return ids[ref - 1];
}

/// `run` is the pre-wired entry point: a self-contained round-trip over the
/// codec, failing (error.Refused) if the vocabulary does not round-trip.
pub fn run() Error!void {
    const demo = [_]u64{ 0x1122334455667788, 0x00000000aabbccdd, 0xdeadbeefcafebabe };
    var buf: [64]u8 = undefined;
    const n = try encode(&demo, &buf);
    var out: [8]u64 = undefined;
    const got = try decode(buf[0..n], &out);
    if (!std.mem.eql(u64, got, &demo)) return error.Refused;
}

test "t16 codec round-trips and refuses past the end" {
    const ids = [_]u64{ 0x1111111111111111, 0x2222222222222222, 0x3333333333333333 };
    var buf: [64]u8 = undefined;
    const n = try encode(&ids, &buf);
    var out: [8]u64 = undefined;
    const got = try decode(buf[0..n], &out);
    try std.testing.expectEqualSlices(u64, &ids, got);
    var buf2: [64]u8 = undefined;
    const n2 = try encode(got, &buf2);
    try std.testing.expectEqualSlices(u8, buf[0..n], buf2[0..n2]);
    try std.testing.expectEqual(@as(?usize, 1), resolve(got, 0x2222222222222222));
    // an id that collides with a present id only in the low 32 bits is not it
    try std.testing.expectEqual(@as(?usize, null), resolve(got, 0xaaaaaaaa22222222));
    try std.testing.expectError(error.Refused, refAt(got, got.len + 1));
    try std.testing.expectError(error.Refused, refAt(got, 0));
    try std.testing.expectError(error.Refused, mustResolve(got, 0xaaaaaaaa22222222));
}
