//! Runtime slot t04-table-strings-bytes: the variable-table wire's inline
//! `string(N)` and `bytes(N)` payloads (docs/SPEC-TABLES.md §3). A string rides
//! as a ranged length then the UTF-8 bytes with no terminator; its interior
//! 0x00 and ill-formed UTF-8 over the USED bytes are damage and refuse. A bytes
//! rides as a ranged length then exactly that many bytes, with neither check. A
//! length outside [0,N] refuses before any payload byte is read.

const std = @import("std");
const packet = @import("packet.zig");

pub const slot = "t04-table-strings-bytes";

/// The inline string payload (kind 12): a ranged length then the bytes, no
/// terminator. Interior 0x00 and ill-formed UTF-8 over the used bytes refuse;
/// the length is checked against the bound before the payload is read.
pub fn TableString(comptime max: u128) type {
    return struct {
        pub fn write(w: *packet.WriteStream, bytes: []const u8) packet.Error!void {
            try w.putString(max, bytes);
        }

        pub fn read(r: *packet.ReadStream, buf: []u8) packet.Error![]u8 {
            return r.getString(max, buf);
        }
    };
}

/// The inline bytes payload (kind 14, element kind 6): a ranged length then
/// exactly that many bytes. No interior-null and no UTF-8 check.
pub fn TableBytes(comptime max: u128) type {
    return struct {
        pub fn write(w: *packet.WriteStream, bytes: []const u8) void {
            w.putRanged(bytes.len, 0, max);
            w.putBytes(bytes);
        }

        pub fn read(r: *packet.ReadStream, buf: []u8) packet.Error![]u8 {
            const len128 = try r.getRanged(0, max);
            const len: usize = @intCast(len128);
            if (len > buf.len) return error.Refused;
            const out = buf[0..len];
            try r.getBytes(out);
            return out;
        }
    };
}

/// run is the pre-wired entry point: it round-trips the stream and blobs
/// instances — string(16), bytes(8) and string(32) — decode -> verify fields ->
/// re-encode byte-identical.
pub fn run() packet.Error!void {
    const Name = TableString(16); // tables/stream Header.name
    const Chunk = TableBytes(8); // tables/stream Chunk.data
    const Asset = TableString(32); // tables/blobs Asset.name

    var buf1: [128]u8 = undefined;
    var w1 = packet.WriteStream.init(&buf1);
    try Name.write(&w1, "hello");
    Chunk.write(&w1, &.{ 0xde, 0xad, 0xbe, 0xef });
    try Asset.write(&w1, "asset");
    w1.flush();
    const n1 = w1.bytesWritten();

    var r1 = packet.ReadStream.init(&buf1, n1);
    var name_buf: [16]u8 = undefined;
    const name = try Name.read(&r1, &name_buf);
    var chunk_buf: [8]u8 = undefined;
    const chunk = try Chunk.read(&r1, &chunk_buf);
    var asset_buf: [32]u8 = undefined;
    const asset = try Asset.read(&r1, &asset_buf);
    try r1.end();

    if (!std.mem.eql(u8, name, "hello")) return error.Refused;
    if (!std.mem.eql(u8, chunk, &.{ 0xde, 0xad, 0xbe, 0xef })) return error.Refused;
    if (!std.mem.eql(u8, asset, "asset")) return error.Refused;

    var buf2: [128]u8 = undefined;
    var w2 = packet.WriteStream.init(&buf2);
    try Name.write(&w2, name);
    Chunk.write(&w2, chunk);
    try Asset.write(&w2, asset);
    w2.flush();
    const n2 = w2.bytesWritten();

    if (n1 != n2) return error.Refused;
    if (!std.mem.eql(u8, buf1[0..n1], buf2[0..n2])) return error.Refused;
}

test "slot t04-table-strings-bytes round-trips the stream and blobs instances" {
    try run();
}

test "slot t04-table-strings-bytes refuses an interior null" {
    const S = TableString(16);

    var wbuf: [64]u8 = undefined;
    var w = packet.WriteStream.init(&wbuf);
    try std.testing.expectError(error.InteriorNull, S.write(&w, "he\x00lo"));

    var dbuf: [64]u8 = undefined;
    var dw = packet.WriteStream.init(&dbuf);
    dw.putRanged(5, 0, 16);
    dw.putBytes("he\x00lo");
    dw.flush();
    var r = packet.ReadStream.init(&dbuf, dw.bytesWritten());
    var sbuf: [16]u8 = undefined;
    try std.testing.expectError(error.InteriorNull, S.read(&r, &sbuf));
}

test "slot t04-table-strings-bytes refuses overlong utf-8" {
    const S = TableString(16);

    var wbuf: [64]u8 = undefined;
    var w = packet.WriteStream.init(&wbuf);
    try std.testing.expectError(error.InvalidUtf8, S.write(&w, &.{ 0xc0, 0xaf }));

    var dbuf: [64]u8 = undefined;
    var dw = packet.WriteStream.init(&dbuf);
    dw.putRanged(2, 0, 16);
    dw.putBytes(&.{ 0xc0, 0xaf });
    dw.flush();
    var r = packet.ReadStream.init(&dbuf, dw.bytesWritten());
    var sbuf: [16]u8 = undefined;
    try std.testing.expectError(error.InvalidUtf8, S.read(&r, &sbuf));
}

test "slot t04-table-strings-bytes refuses a length over the bound before the payload" {
    const S = TableString(16);
    const B = TableBytes(8);

    var sbuf_raw: [64]u8 = undefined;
    var sw = packet.WriteStream.init(&sbuf_raw);
    sw.putRanged(17, 0, 16);
    sw.putBytes("hi");
    sw.flush();
    var sr = packet.ReadStream.init(&sbuf_raw, sw.bytesWritten());
    var sbuf: [16]u8 = undefined;
    try std.testing.expectError(error.Refused, S.read(&sr, &sbuf));

    var bbuf_raw: [64]u8 = undefined;
    var bw = packet.WriteStream.init(&bbuf_raw);
    bw.putRanged(9, 0, 8);
    bw.putBytes(&.{ 1, 2, 3 });
    bw.flush();
    var br = packet.ReadStream.init(&bbuf_raw, bw.bytesWritten());
    var bbuf: [8]u8 = undefined;
    try std.testing.expectError(error.Refused, B.read(&br, &bbuf));
}

test "slot t04-table-strings-bytes bytes payload carries no null or utf-8 check" {
    const B = TableBytes(8);

    var buf: [64]u8 = undefined;
    var w = packet.WriteStream.init(&buf);
    B.write(&w, &.{ 0x00, 0xff, 0xc0, 0xaf });
    w.flush();

    var r = packet.ReadStream.init(&buf, w.bytesWritten());
    var bbuf: [8]u8 = undefined;
    const got = try B.read(&r, &bbuf);
    try std.testing.expectEqualSlices(u8, &.{ 0x00, 0xff, 0xc0, 0xaf }, got);
    try r.end();
}

test "slot t04-table-strings-bytes decodes the stream corpus vector" {
    const S = TableString(16);
    const B = TableBytes(8);

    var raw: [256]u8 = undefined;
    var file = try std.fs.cwd().openFile("vector.bin", .{});
    defer file.close();
    const n = try file.readAll(&raw);
    const data = raw[0..n];

    var r = packet.ReadStream.init(data, data.len);
    var name_buf: [16]u8 = undefined;
    const name = try S.read(&r, &name_buf);
    var chunk_buf: [8]u8 = undefined;
    const chunk = try B.read(&r, &chunk_buf);
    try r.end();

    try std.testing.expectEqualStrings("hello", name);
    try std.testing.expectEqualSlices(u8, &.{ 0xde, 0xad, 0xbe, 0xef }, chunk);

    var out: [64]u8 = undefined;
    var w = packet.WriteStream.init(&out);
    try S.write(&w, name);
    B.write(&w, chunk);
    w.flush();
    const m = w.bytesWritten();
    try std.testing.expectEqual(data.len, m);
    try std.testing.expectEqualSlices(u8, data, out[0..m]);
}
