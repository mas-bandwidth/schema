//! Basic wire primitives for the Zig port of mas-bandwidth/schema.
//!
//! Everything the generated table/message code needs from the wire:
//! canonical unsigned LEB128 (SPEC-TABLES: every length, count and index),
//! little-endian fixed-width integers and floats, length-prefixed byte
//! strings, and the CRC-32C trailer. Readers refuse truncated input,
//! non-canonical (overlong) LEB128, and LEB128 values that overflow 64 bits.

const std = @import("std");

pub const Error = error{
    Truncated,
    NonCanonicalLeb128,
    Leb128Overflow,
    LengthOverflow,
};

pub const Reader = struct {
    buf: []const u8,
    pos: usize = 0,

    pub fn init(buf: []const u8) Reader {
        return .{ .buf = buf };
    }

    pub fn remaining(self: *const Reader) usize {
        return self.buf.len - self.pos;
    }

    pub fn readByte(self: *Reader) Error!u8 {
        if (self.pos >= self.buf.len) return error.Truncated;
        defer self.pos += 1;
        return self.buf[self.pos];
    }

    /// Canonical unsigned LEB128: minimal encoding, at most 64 bits.
    pub fn readUleb128(self: *Reader) Error!u64 {
        var result: u64 = 0;
        var shift: u6 = 0;
        var count: usize = 0;
        while (true) {
            const b = try self.readByte();
            count += 1;
            if (count > 10) return error.Leb128Overflow;
            const low: u64 = b & 0x7f;
            if (shift == 63 and low > 1) return error.Leb128Overflow;
            result |= low << shift;
            if (b & 0x80 == 0) {
                // Canonical form: a multi-byte encoding must not end in a
                // group that could have been folded into fewer bytes.
                if (count > 1 and low == 0 and (self.buf[self.pos - 1] & 0x7f) == 0 and count == minimalBytes(result))
                    return error.NonCanonicalLeb128;
                if (count != minimalBytes(result)) return error.NonCanonicalLeb128;
                return result;
            }
            if (shift == 63) return error.Leb128Overflow;
            shift += 7;
            if (shift > 63) shift = 63;
        }
    }

    fn minimalBytes(v: u64) usize {
        var n: usize = 1;
        var x = v >> 7;
        while (x != 0) : (x >>= 7) n += 1;
        return n;
    }

    pub fn readFixed(self: *Reader, comptime T: type) Error!T {
        const bytes = @sizeOf(T);
        if (self.remaining() < bytes) return error.Truncated;
        const slice = self.buf[self.pos..][0..bytes];
        self.pos += bytes;
        return switch (@typeInfo(T)) {
            .int => std.mem.readInt(T, slice, .little),
            .float => @bitCast(std.mem.readInt(@Int(.unsigned, @bitSizeOf(T)), slice, .little)),
            else => @compileError("readFixed supports ints and floats"),
        };
    }

    pub fn readBytes(self: *Reader, len: usize) Error![]const u8 {
        if (self.remaining() < len) return error.Truncated;
        defer self.pos += len;
        return self.buf[self.pos..][0..len];
    }

    /// LEB128 length followed by that many bytes.
    pub fn readLengthPrefixed(self: *Reader) Error![]const u8 {
        const len64 = try self.readUleb128();
        const len = std.math.cast(usize, len64) orelse return error.LengthOverflow;
        return self.readBytes(len);
    }
};

pub const Writer = struct {
    list: std.ArrayList(u8) = .empty,

    pub fn deinit(self: *Writer, allocator: std.mem.Allocator) void {
        self.list.deinit(allocator);
    }

    pub fn written(self: *const Writer) []const u8 {
        return self.list.items;
    }

    pub fn writeUleb128(self: *Writer, allocator: std.mem.Allocator, v: u64) !void {
        var x = v;
        while (true) {
            var b: u8 = @truncate(x & 0x7f);
            x >>= 7;
            if (x != 0) b |= 0x80;
            try self.list.append(allocator, b);
            if (x == 0) break;
        }
    }

    pub fn writeFixed(self: *Writer, allocator: std.mem.Allocator, comptime T: type, v: T) !void {
        var buf: [@sizeOf(T)]u8 = undefined;
        switch (@typeInfo(T)) {
            .int => std.mem.writeInt(T, &buf, v, .little),
            .float => std.mem.writeInt(@Int(.unsigned, @bitSizeOf(T)), &buf, @bitCast(v), .little),
            else => @compileError("writeFixed supports ints and floats"),
        }
        try self.list.appendSlice(allocator, &buf);
    }

    pub fn writeLengthPrefixed(self: *Writer, allocator: std.mem.Allocator, bytes: []const u8) !void {
        try self.writeUleb128(allocator, bytes.len);
        try self.list.appendSlice(allocator, bytes);
    }
};

/// CRC-32C (Castagnoli, reflected, poly 0x82F63B78), as the form trailers use.
pub fn crc32c(data: []const u8) u32 {
    var crc: u32 = 0xffff_ffff;
    for (data) |b| {
        crc ^= b;
        for (0..8) |_| {
            crc = if (crc & 1 != 0) (crc >> 1) ^ 0x82f6_3b78 else crc >> 1;
        }
    }
    return crc ^ 0xffff_ffff;
}

test "uleb128 round trip and canonical refusal" {
    const alloc = std.testing.allocator;
    var w: Writer = .{};
    defer w.deinit(alloc);
    for ([_]u64{ 0, 1, 63, 64, 127, 128, 300, 16384, 1 << 32, std.math.maxInt(u64) }) |v| {
        try w.writeUleb128(alloc, v);
        var r = Reader.init(w.written());
        try std.testing.expectEqual(v, try r.readUleb128());
        w.list.clearRetainingCapacity();
    }
    // Overlong encoding of 1 (0x81 0x00) is not canonical.
    var r = Reader.init(&.{ 0x81, 0x00 });
    try std.testing.expectError(error.NonCanonicalLeb128, r.readUleb128());
    // Eleven continuation bytes overflow 64 bits.
    var r2 = Reader.init(&.{ 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01 });
    try std.testing.expectError(error.Leb128Overflow, r2.readUleb128());
    // Truncated continuation.
    var r3 = Reader.init(&.{0x80});
    try std.testing.expectError(error.Truncated, r3.readUleb128());
}

test "fixed little-endian and length-prefixed round trip" {
    const alloc = std.testing.allocator;
    var w: Writer = .{};
    defer w.deinit(alloc);
    try w.writeFixed(alloc, u32, 0xdead_beef);
    try w.writeFixed(alloc, i16, -1234);
    try w.writeFixed(alloc, f64, 1.5);
    try w.writeLengthPrefixed(alloc, "schema");
    var r = Reader.init(w.written());
    try std.testing.expectEqual(@as(u32, 0xdead_beef), try r.readFixed(u32));
    try std.testing.expectEqual(@as(i16, -1234), try r.readFixed(i16));
    try std.testing.expectEqual(@as(f64, 1.5), try r.readFixed(f64));
    try std.testing.expectEqualStrings("schema", try r.readLengthPrefixed());
    try std.testing.expectError(error.Truncated, r.readByte());
}

test "crc32c known vector" {
    // CRC-32C("123456789") = 0xE3069283 (standard check value).
    try std.testing.expectEqual(@as(u32, 0xe306_9283), crc32c("123456789"));
    try std.testing.expectEqual(@as(u32, 0), crc32c(""));
}
