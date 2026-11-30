//! The schema packet wire for the Zig port, from docs/PACKET-WIRE-ALGORITHM.md.
//!
//! A packet carries no form byte, no framing, no terminator, no trailer.
//! The stream is a bit cursor over a byte buffer, LSB-first; multi-byte
//! quantities are little-endian in the serialize sense. Reads refuse
//! everything, in every build; writes assume trusted data (SPEC §5).

const std = @import("std");

pub const Error = error{
    Exhausted,
    Refused,
    NonFiniteFloat,
    InvalidUtf8,
    InteriorNull,
    OutOfRange,
};

/// bits_required(min, max): 0 when min == max, else bitlen(max - min).
pub fn bitsRequired(min: u128, max: u128) u7 {
    if (min == max) return 0;
    return @intCast(std.math.log2_int(u128, max - min) + 1);
}

pub const WriteStream = struct {
    data: []u8, // length a multiple of 8
    scratch: u64 = 0,
    scratch_bits: u6 = 0,
    bits_written: i64 = 0,
    word_index: usize = 0,

    pub fn init(data: []u8) WriteStream {
        std.debug.assert(data.len % 8 == 0);
        @memset(data, 0);
        return .{ .data = data };
    }

    pub fn putBits(self: *WriteStream, value: u32, n: u6) void {
        std.debug.assert(n >= 1);
        self.scratch |= @as(u64, value) << self.scratch_bits;
        const new_bits: u7 = @as(u7, self.scratch_bits) + n;
        if (new_bits >= 64) {
            std.mem.writeInt(u64, self.data[self.word_index * 8 ..][0..8], self.scratch, .little);
            self.word_index += 1;
            self.scratch = if (self.scratch_bits == 0) 0 else @as(u64, value) >> @intCast(64 - @as(u7, self.scratch_bits));
            self.scratch_bits = @intCast(new_bits - 64);
        } else {
            self.scratch_bits = @intCast(new_bits);
        }
        self.bits_written += n;
    }

    pub fn putValue(self: *WriteStream, value: u64, n: u7) void {
        if (n == 0) return;
        if (n <= 32) {
            self.putBits(@truncate(value), @intCast(n));
        } else {
            self.putBits(@truncate(value), 32);
            self.putBits(@truncate(value >> 32), @intCast(n - 32));
        }
    }

    pub fn putGroups32(self: *WriteStream, value: u128, n: u8) void {
        var placed: u8 = 0;
        while (placed < n) {
            const take: u8 = @min(@as(u8, 32), n - placed);
            self.putBits(@truncate(value >> @intCast(placed)), @intCast(take));
            placed += take;
        }
    }

    pub fn putRanged(self: *WriteStream, value: u128, min: u128, max: u128) void {
        const n = bitsRequired(min, max);
        if (n == 0) return;
        self.putGroups32(value - min, n);
    }

    pub fn putBool(self: *WriteStream, v: bool) void {
        self.putBits(if (v) 1 else 0, 1);
    }

    pub fn alignWrite(self: *WriteStream) void {
        const rem: u6 = @intCast(@mod(self.bits_written, 8));
        if (rem != 0) self.putBits(0, @intCast(8 - @as(u7, rem)));
    }

    pub fn putBytes(self: *WriteStream, src: []const u8) void {
        self.alignWrite();
        if (self.scratch_bits != 0) {
            std.mem.writeInt(u64, self.data[self.word_index * 8 ..][0..8], self.scratch, .little);
        }
        const byte_cursor: usize = @intCast(@divTrunc(self.bits_written, 8));
        @memcpy(self.data[byte_cursor..][0..src.len], src);
        self.bits_written += @intCast(8 * src.len);
        self.word_index = @intCast(@divTrunc(self.bits_written, 64));
        const tail_bits: u6 = @intCast(@mod(self.bits_written, 64));
        self.scratch_bits = tail_bits;
        self.scratch = 0;
        if (tail_bits != 0) {
            const word_start: usize = @intCast(@divTrunc(self.bits_written, 64) * 8);
            const partial = std.mem.readInt(u64, self.data[word_start..][0..8], .little);
            self.scratch = partial & maskBits(tail_bits);
        }
    }

    fn maskBits(n: u6) u64 {
        if (n == 0) return 0;
        return (@as(u64, 1) << n) - 1;
    }

    pub fn putString(self: *WriteStream, comptime max: u128, bytes: []const u8) !void {
        // Write-side contract for assert legs is a refusal in every build here:
        // no interior 0x00 and well-formed UTF-8, checked before writing.
        for (bytes) |b| if (b == 0) return error.InteriorNull;
        if (!std.unicode.utf8ValidateSlice(bytes)) return error.InvalidUtf8;
        self.putRanged(bytes.len, 0, max);
        self.putBytes(bytes);
    }

    pub fn putFloat32(self: *WriteStream, v: f32) void {
        std.debug.assert(std.math.isFinite(v));
        self.putValue(@as(u32, @bitCast(v)), 32);
    }

    pub fn putFloat64(self: *WriteStream, v: f64) void {
        std.debug.assert(std.math.isFinite(v));
        self.putValue(@as(u64, @bitCast(v)), 64);
    }

    pub fn flush(self: *WriteStream) void {
        if (self.scratch_bits != 0) {
            std.mem.writeInt(u64, self.data[self.word_index * 8 ..][0..8], self.scratch, .little);
            self.scratch = 0;
            self.scratch_bits = 0;
            self.word_index += 1;
        }
    }

    pub fn bytesWritten(self: *const WriteStream) usize {
        return @intCast(@divTrunc(self.bits_written + 7, 8));
    }
};

pub const ReadStream = struct {
    data: []const u8, // allocation extends at least 8 bytes past num_bytes
    num_bytes: usize,
    bits_read: i64 = 0,
    failed: bool = false,

    pub fn init(data: []const u8, num_bytes: usize) ReadStream {
        return .{ .data = data, .num_bytes = num_bytes };
    }

    pub fn getBits(self: *ReadStream, n: u6) Error!u32 {
        if (self.failed or self.bits_read + n > 8 * @as(i64, @intCast(self.num_bytes))) {
            self.failed = true;
            return error.Exhausted;
        }
        const byte_pos: usize = @intCast(@divTrunc(self.bits_read, 8));
        var window_bytes: [8]u8 = @splat(0);
        const avail = @min(@as(usize, 8), self.data.len - byte_pos);
        @memcpy(window_bytes[0..avail], self.data[byte_pos..][0..avail]);
        const window = std.mem.readInt(u64, &window_bytes, .little);
        const shift: u6 = @intCast(@mod(self.bits_read, 8));
        const mask: u64 = if (n == 32) 0xffff_ffff else (@as(u64, 1) << n) - 1;
        const out: u32 = @truncate((window >> shift) & mask);
        self.bits_read += n;
        return out;
    }

    pub fn getValue(self: *ReadStream, n: u7) Error!u64 {
        if (n == 0) {
            if (self.failed) return error.Exhausted;
            return 0;
        }
        if (n <= 32) return try self.getBits(@intCast(n));
        const lo = try self.getBits(32);
        const hi = try self.getBits(@intCast(n - 32));
        return (@as(u64, hi) << 32) | lo;
    }

    pub fn getGroups32(self: *ReadStream, n: u8) Error!u128 {
        var result: u128 = 0;
        var placed: u8 = 0;
        while (placed < n) {
            const take: u8 = @min(@as(u8, 32), n - placed);
            result |= @as(u128, try self.getBits(@intCast(take))) << @intCast(placed);
            placed += take;
        }
        return result;
    }

    pub fn getRanged(self: *ReadStream, min: u128, max: u128) Error!u128 {
        const n = bitsRequired(min, max);
        if (n == 0) {
            if (self.failed) return error.Exhausted;
            return min;
        }
        const offset = try self.getGroups32(n);
        if (offset > max - min) return error.Refused;
        return min + offset;
    }

    pub fn getBool(self: *ReadStream) Error!bool {
        return (try self.getBits(1)) != 0;
    }

    pub fn alignRead(self: *ReadStream) Error!void {
        const rem: u6 = @intCast(@mod(self.bits_read, 8));
        if (rem != 0) {
            if ((try self.getBits(@intCast(8 - @as(u7, rem)))) != 0) return error.Refused;
        }
    }

    pub fn getBytes(self: *ReadStream, dst: []u8) Error!void {
        try self.alignRead();
        if (@as(i64, @intCast(dst.len)) > @divTrunc(8 * @as(i64, @intCast(self.num_bytes)) - self.bits_read, 8))
            return error.Exhausted;
        const byte_pos: usize = @intCast(@divTrunc(self.bits_read, 8));
        @memcpy(dst, self.data[byte_pos..][0..dst.len]);
        self.bits_read += @intCast(8 * dst.len);
    }

    pub fn getString(self: *ReadStream, comptime max: u128, buf: []u8) Error![]u8 {
        const len128 = try self.getRanged(0, max);
        const len: usize = @intCast(len128);
        if (len > buf.len) return error.Refused;
        const out = buf[0..len];
        try self.getBytes(out);
        for (out) |b| if (b == 0) return error.InteriorNull;
        if (!std.unicode.utf8ValidateSlice(out)) return error.InvalidUtf8;
        return out;
    }

    pub fn getFloat32(self: *ReadStream) Error!f32 {
        const bits = try self.getValue(32);
        const v: f32 = @bitCast(@as(u32, @truncate(bits)));
        if (!std.math.isFinite(v)) return error.NonFiniteFloat;
        return v;
    }

    pub fn getFloat64(self: *ReadStream) Error!f64 {
        const bits = try self.getValue(64);
        const v: f64 = @bitCast(bits);
        if (!std.math.isFinite(v)) return error.NonFiniteFloat;
        return v;
    }

    /// END: run once after the top-level object.
    pub fn end(self: *ReadStream) Error!void {
        const remaining: i64 = 8 * @as(i64, @intCast(self.num_bytes)) - self.bits_read;
        if (remaining >= 8) return error.Refused;
        if (remaining == 0) return;
        if ((try self.getBits(@intCast(remaining))) != 0) return error.Refused;
    }
};

/// Compressed float constants (SPEC §2.5), folded with f32 arithmetic.
pub const CompressedFloat = struct {
    steps: u32,
    wire_bits: u7,
    delta: f32,
    min: f32,
    max: f32,

    pub fn init(min: f32, max: f32, resolution: f32) CompressedFloat {
        const delta = max - min;
        var values = delta / resolution;
        values = std.math.clamp(values, 1, 4_294_967_040.0);
        const steps: u32 = @intFromFloat(@ceil(values));
        return .{ .steps = steps, .wire_bits = bitsRequired(0, steps), .delta = delta, .min = min, .max = max };
    }

    pub fn write(self: *const CompressedFloat, w: *WriteStream, value: f32) Error!void {
        if (!std.math.isFinite(value) or value < self.min or value > self.max) return error.OutOfRange;
        const normalized = (value - self.min) / self.delta;
        // The product rounds to f32 before 0.5 is added; never one fused step.
        const scaled = normalized * @as(f32, @floatFromInt(self.steps));
        var integer: u32 = @intFromFloat(@floor(scaled + 0.5));
        if (integer > self.steps) integer = self.steps;
        w.putBits(integer, @intCast(self.wire_bits));
    }

    pub fn read(self: *const CompressedFloat, r: *ReadStream) Error!f32 {
        const integer = try r.getBits(@intCast(self.wire_bits));
        if (integer > self.steps) return error.Refused;
        const normalized = @as(f32, @floatFromInt(integer)) / @as(f32, @floatFromInt(self.steps));
        // The product rounds to f32 before min is added.
        const scaled = normalized * self.delta;
        return scaled + self.min;
    }
};

test "lsb-first bit packing across a qword" {
    var buf: [16]u8 = undefined;
    var w = WriteStream.init(&buf);
    w.putBits(0b101, 3);
    w.putBits(0x1ff, 9);
    w.putValue(0xdead_beef_cafe, 48);
    w.flush();
    try std.testing.expectEqual(@as(usize, 8), w.bytesWritten());
    var r = ReadStream.init(&buf, 8);
    try std.testing.expectEqual(@as(u32, 0b101), try r.getBits(3));
    try std.testing.expectEqual(@as(u32, 0x1ff), try r.getBits(9));
    try std.testing.expectEqual(@as(u64, 0xdead_beef_cafe), try r.getValue(48));
    try r.end();
}

test "ranged, degenerate, align and string" {
    var buf: [32]u8 = undefined;
    var w = WriteStream.init(&buf);
    w.putRanged(7, 5, 12); // 3 bits, offset 2
    w.putRanged(42, 42, 42); // zero bits
    try w.putString(15, "hi");
    w.flush();
    var r = ReadStream.init(&buf, w.bytesWritten());
    try std.testing.expectEqual(@as(u128, 7), try r.getRanged(5, 12));
    try std.testing.expectEqual(@as(u128, 42), try r.getRanged(42, 42));
    var sbuf: [16]u8 = undefined;
    try std.testing.expectEqualStrings("hi", try r.getString(15, &sbuf));
    try r.end();
    // ranged offset above the span refuses
    var bad: [8]u8 = .{ 0xff, 0, 0, 0, 0, 0, 0, 0 };
    var r2 = ReadStream.init(&bad, 8);
    try std.testing.expectError(error.Refused, r2.getRanged(0, 2));
    // nonzero align padding refuses
    var bad2: [8]u8 = .{ 0b1010, 0, 0, 0, 0, 0, 0, 0 };
    var r3 = ReadStream.init(&bad2, 8);
    _ = try r3.getBits(1);
    try std.testing.expectError(error.Refused, r3.alignRead());
}

test "floats: finite round trip, non-finite refused" {
    var buf: [16]u8 = undefined;
    var w = WriteStream.init(&buf);
    w.putFloat32(-0.0);
    w.putFloat64(1.5);
    w.flush();
    var r = ReadStream.init(&buf, w.bytesWritten());
    const f = try r.getFloat32();
    try std.testing.expectEqual(@as(u32, 0x8000_0000), @as(u32, @bitCast(f)));
    try std.testing.expectEqual(@as(f64, 1.5), try r.getFloat64());
    var nanbuf: [8]u8 = undefined;
    var w2 = WriteStream.init(&nanbuf);
    w2.putValue(0x7fc0_0000, 32);
    w2.flush();
    var r2 = ReadStream.init(&nanbuf, 8);
    try std.testing.expectError(error.NonFiniteFloat, r2.getFloat32());
}

test "compressed float endpoints and refusal above steps" {
    const cf = CompressedFloat.init(0.0, 1.0, 0.01);
    try std.testing.expectEqual(@as(u32, 100), cf.steps);
    var buf: [8]u8 = undefined;
    var w = WriteStream.init(&buf);
    try cf.write(&w, 0.0);
    try cf.write(&w, 1.0);
    w.flush();
    var r = ReadStream.init(&buf, w.bytesWritten());
    try std.testing.expectEqual(@as(f32, 0.0), try cf.read(&r));
    try std.testing.expectEqual(@as(f32, 1.0), try cf.read(&r));
    try std.testing.expectError(error.OutOfRange, cf.write(&w, 1.5));
    var bad: [8]u8 = .{ 0xff, 0, 0, 0, 0, 0, 0, 0 };
    var r2 = ReadStream.init(&bad, 8);
    try std.testing.expectError(error.Refused, cf.read(&r2));
}
