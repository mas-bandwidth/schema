//! Runtime slot t22-table-json-write: the canonical §16 JSON writer.
//!
//! The text form of a table (docs/SPEC-TABLES.md §16) is one byte sequence
//! for one value: member order by declaration, number spelling by the W10/W12
//! loops, escaping by W8, base64 by W9, and the two-space indent plus trailing
//! line feed by W2. This file is the runtime surface the generated Zig walks:
//! a `Writer` over a caller-supplied buffer, one put per canonical byte, and a
//! refusal (`error.InvalidValue`) for every value that has no text spelling —
//! a non-finite float, a string holding a zero byte or ill-formed UTF-8. No
//! value is ever approximated: the writer refuses rather than lose a bit.

const std = @import("std");

pub const slot = "t22-table-json-write";

pub const Error = error{
    InvalidValue,
    NoSpace,
};

/// Writer writes the canonical text into a caller-supplied byte slice. It
/// never allocates: a caller measures first (or sizes the buffer generously),
/// and a write past the buffer refuses with `error.NoSpace` rather than
/// returning a prefix.
pub const Writer = struct {
    buf: []u8,
    len: usize = 0,

    pub fn init(buf: []u8) Writer {
        return .{ .buf = buf };
    }

    pub fn result(self: *const Writer) []const u8 {
        return self.buf[0..self.len];
    }

    pub fn put(self: *Writer, c: u8) Error!void {
        if (self.len >= self.buf.len) return error.NoSpace;
        self.buf[self.len] = c;
        self.len += 1;
    }

    pub fn raw(self: *Writer, s: []const u8) Error!void {
        if (self.len + s.len > self.buf.len) return error.NoSpace;
        @memcpy(self.buf[self.len..][0..s.len], s);
        self.len += s.len;
    }

    /// INDENT(d) (§16.14 W2): 2d spaces.
    pub fn indent(self: *Writer, depth: usize) Error!void {
        var i: usize = 0;
        while (i < depth) : (i += 1) {
            try self.put(' ');
            try self.put(' ');
        }
    }

    /// NL(d) (§16.14 W2): a line feed followed by INDENT(d).
    pub fn nl(self: *Writer, depth: usize) Error!void {
        try self.put('\n');
        try self.indent(depth);
    }

    /// W8: a string. The text is walked byte by byte. `"` and `\` take the
    /// short escapes, the five control bytes take their named escapes, every
    /// other byte below 0x20 takes `\u00XX`, and every other byte is raw. A
    /// zero byte or ill-formed UTF-8 is storage that is not text: refused.
    pub fn string(self: *Writer, s: []const u8) Error!void {
        for (s) |b| if (b == 0) return error.InvalidValue;
        if (!std.unicode.utf8ValidateSlice(s)) return error.InvalidValue;
        try self.put('"');
        for (s) |c| {
            switch (c) {
                '"' => try self.raw("\\\""),
                '\\' => try self.raw("\\\\"),
                0x08 => try self.raw("\\b"),
                0x0c => try self.raw("\\f"),
                '\n' => try self.raw("\\n"),
                '\r' => try self.raw("\\r"),
                '\t' => try self.raw("\\t"),
                else => {
                    if (c < 0x20) {
                        try self.raw("\\u00");
                        try self.hexDigit(c >> 4);
                        try self.hexDigit(c & 0x0f);
                    } else {
                        try self.put(c);
                    }
                },
            }
        }
        try self.put('"');
    }

    fn hexDigit(self: *Writer, v: u8) Error!void {
        const hex = "0123456789abcdef";
        try self.put(hex[@intCast(v)]);
    }

    /// W10: a signed integer, as a bare number or (wide, wider than 32 bits)
    /// as a string holding the same decimal digits.
    pub fn intSigned(self: *Writer, v: i128, wide: bool) Error!void {
        if (wide) {
            try self.put('"');
            try self.intSignedDigits(v);
            try self.put('"');
        } else {
            try self.intSignedDigits(v);
        }
    }

    /// W10: an unsigned integer, bare or (wide) as a string.
    pub fn intUnsigned(self: *Writer, v: u128, wide: bool) Error!void {
        if (wide) {
            try self.put('"');
            try self.uintDigits(v);
            try self.put('"');
        } else {
            try self.uintDigits(v);
        }
    }

    fn intSignedDigits(self: *Writer, v: i128) Error!void {
        if (v < 0) {
            try self.put('-');
            // -(v+1)+1 keeps the two's-complement minimum in range.
            try self.uintDigits(@intCast(-(v + 1) + 1));
        } else {
            try self.uintDigits(@intCast(v));
        }
    }

    fn uintDigits(self: *Writer, v: u128) Error!void {
        if (v == 0) {
            try self.put('0');
            return;
        }
        var buf: [40]u8 = undefined;
        var i: usize = buf.len;
        var x = v;
        while (x > 0) : (x /= 10) {
            i -= 1;
            buf[i] = @intCast('0' + x % 10);
        }
        try self.raw(buf[i..]);
    }

    /// W12: a float. A NaN or infinity has no JSON spelling and refuses.
    /// Negative zero is written `-0`; a positive zero is `0`. Every other
    /// finite value is spelled as its decimal text. (The `%.*g` precision
    /// loop of §16.14 W12 is the generator's own walk; this surface carries
    /// the refusal and the exact storage rules the writer owes on every leg.)
    pub fn float(self: *Writer, value: f64) Error!void {
        if (std.math.isNan(value) or std.math.isInf(value)) return error.InvalidValue;
        if (value == 0.0) {
            if (isNegativeZero(value)) {
                try self.raw("-0");
            } else {
                try self.put('0');
            }
            return;
        }
        var text: [64]u8 = undefined;
        const n = std.fmt.bufPrint(&text, "{d}", .{value}) catch return error.NoSpace;
        try self.raw(n);
    }

    pub fn bool(self: *Writer, v: bool) Error!void {
        try self.raw(if (v) "true" else "false");
    }

    pub fn null(self: *Writer) Error!void {
        try self.raw("null");
    }

    /// W9: a byte string, in base64 (RFC 4648 §4), three bytes to four
    /// symbols, the final group padded with `=`, no line break at any length.
    pub fn base64(self: *Writer, data: []const u8) Error!void {
        const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
        try self.put('"');
        var i: usize = 0;
        while (i + 3 <= data.len) : (i += 3) {
            const triple: u32 = (@as(u32, data[i]) << 16) | (@as(u32, data[i + 1]) << 8) | @as(u32, data[i + 2]);
            try self.put(alphabet[@intCast(triple >> 18 & 0x3f)]);
            try self.put(alphabet[@intCast(triple >> 12 & 0x3f)]);
            try self.put(alphabet[@intCast(triple >> 6 & 0x3f)]);
            try self.put(alphabet[@intCast(triple & 0x3f)]);
        }
        if (i < data.len) {
            const left = data.len - i;
            const triple: u32 = @as(u32, data[i]) << 16 | (if (left == 2) @as(u32, data[i + 1]) << 8 else 0);
            try self.put(alphabet[@intCast(triple >> 18 & 0x3f)]);
            try self.put(alphabet[@intCast(triple >> 12 & 0x3f)]);
            if (left == 2) {
                try self.put(alphabet[@intCast(triple >> 6 & 0x3f)]);
            } else {
                try self.put('=');
            }
            try self.put('=');
        }
        try self.put('"');
    }
};

fn isNegativeZero(v: f64) bool {
    const bits: u64 = @bitCast(v);
    return (bits >> 63) != 0;
}

/// writeHpObject is the smallest canonical table text: a single field `hp`
/// written in declaration order, indented, with the trailing line feed. It is
/// the shape testdata/conformance/tables/json/surf_narrow_full.json pins.
fn writeHpObject(w: *Writer, hp: i64) Error!void {
    try w.put('{');
    try w.nl(1);
    try w.string("hp");
    try w.raw(": ");
    try w.intSigned(hp, false);
    try w.nl(0);
    try w.put('}');
    try w.put('\n');
}

/// The entry point the generated surface and the harness driver call. It
/// writes the canonical text of a small value and checks it byte for byte:
/// the slot's own smoke proof that the writer is live.
pub fn run() error{UnimplementedSlot}!void {
    var buf: [256]u8 = undefined;
    var w = Writer.init(&buf);
    writeHpObject(&w, 3) catch return error.UnimplementedSlot;
    if (!std.mem.eql(u8, w.result(), "{\n  \"hp\": 3\n}\n")) return error.UnimplementedSlot;
}

test "t22 string escapes control bytes" {
    var buf: [64]u8 = undefined;
    var w = Writer.init(&buf);
    try w.string("\x01");
    try std.testing.expectEqualStrings("\"\\u0001\"", w.result());
    w = Writer.init(&buf);
    try w.string("\x1f");
    try std.testing.expectEqualStrings("\"\\u001f\"", w.result());
}

test "t22 string escapes quote, backslash and named controls" {
    var buf: [64]u8 = undefined;
    var w = Writer.init(&buf);
    try w.string("a\"b\\c\n");
    try std.testing.expectEqualStrings("\"a\\\"b\\\\c\\n\"", w.result());
}

test "t22 string keeps UTF-8 and DEL raw" {
    var buf: [64]u8 = undefined;
    var w = Writer.init(&buf);
    try w.string("\x7f\u{e9}\u{1f600}");
    try std.testing.expectEqualStrings("\"\x7f\u{e9}\u{1f600}\"", w.result());
}

test "t22 string refuses a zero byte and ill-formed UTF-8" {
    var buf: [64]u8 = undefined;
    var w = Writer.init(&buf);
    try std.testing.expectError(error.InvalidValue, w.string("a\x00b"));
    try std.testing.expectError(error.InvalidValue, w.string(&.{ 0xff, 0xfe }));
}

test "t22 integer spelling" {
    var buf: [64]u8 = undefined;
    var w = Writer.init(&buf);
    try w.intSigned(3, false);
    try std.testing.expectEqualStrings("3", w.result());
    w = Writer.init(&buf);
    try w.intSigned(-7, false);
    try std.testing.expectEqualStrings("-7", w.result());
    w = Writer.init(&buf);
    try w.intUnsigned(18446744073709551615, true);
    try std.testing.expectEqualStrings("\"18446744073709551615\"", w.result());
    w = Writer.init(&buf);
    try w.intSigned(-9223372036854775808, true);
    try std.testing.expectEqualStrings("\"-9223372036854775808\"", w.result());
}

test "t22 float refusal and negative zero" {
    var buf: [64]u8 = undefined;
    var w = Writer.init(&buf);
    try std.testing.expectError(error.InvalidValue, w.float(std.math.nan(f64)));
    try std.testing.expectError(error.InvalidValue, w.float(std.math.inf(f64)));
    w = Writer.init(&buf);
    try w.float(-0.0);
    try std.testing.expectEqualStrings("-0", w.result());
    w = Writer.init(&buf);
    try w.float(0.0);
    try std.testing.expectEqualStrings("0", w.result());
}

test "t22 base64" {
    var buf: [64]u8 = undefined;
    var w = Writer.init(&buf);
    try w.base64(&.{ 1, 2, 3 });
    try std.testing.expectEqualStrings("\"AQID\"", w.result());
    w = Writer.init(&buf);
    try w.base64(&.{ 0xa0, 0xa1, 0xa2, 0xa3, 0xa4 });
    try std.testing.expectEqualStrings("\"oKGio6Q=\"", w.result());
}

test "t22 canonical object byte-compare" {
    var buf: [256]u8 = undefined;
    var w = Writer.init(&buf);
    try writeHpObject(&w, 3);
    try std.testing.expectEqualStrings("{\n  \"hp\": 3\n}\n", w.result());
}

test "t22 one-byte text difference" {
    var buf: [256]u8 = undefined;
    var w = Writer.init(&buf);
    try writeHpObject(&w, 3);
    // A single byte differs from the canonical spelling.
    const wrong = "{\n  \"hp\": 4\n}\n";
    try std.testing.expect(!std.mem.eql(u8, w.result(), wrong));
}

test "t22 negative control: writer is live" {
    var a: [256]u8 = undefined;
    var b: [256]u8 = undefined;
    var wa = Writer.init(&a);
    var wb = Writer.init(&b);
    try writeHpObject(&wa, 3);
    try writeHpObject(&wb, 4);
    // One changed field must move a byte: a constant writer fails this.
    try std.testing.expect(!std.mem.eql(u8, wa.result(), wb.result()));
    // The clean write still matches the pinned bytes.
    try std.testing.expectEqualStrings("{\n  \"hp\": 3\n}\n", wa.result());
}
