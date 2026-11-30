//! Runtime slot t13-table-unions-table-arms: a union whose arms are tables
//! (docs/SPEC-TABLES.md §2.6, §3, kind 15 over kind 13 arms).
//!
//! The demo closure is the shared corpus shape in miniature:
//!
//!     table Payload { count int32; grade uint8 | min = 0, max = 7; flag bool }
//!     union Choice  { first Payload; second Payload }
//!     table Root    { pick Choice }
//!
//! The variable form is form byte `1`, a root body, and the trailing id table
//! (final eight bytes = entry count, the entries before it). A union field
//! rides under kind `15`: an arm id reference, then — when not `0` — the arm's
//! kind (`13` for a table arm), the arm's `L`, and the arm body. A table arm's
//! body is the ordinary field sequence terminated by a zero reference.
//!
//! The card's contract, held here:
//!   - the tag selects exactly one table arm, and only that arm is decoded;
//!   - a tag above the arm count refuses every build (the wire spells it as an
//!     arm reference past the id table, `wire_damaged`; a writer spells it as
//!     an out-of-contract tag, InvalidValue);
//!   - the selected arm is built from declared defaults on every selection, so
//!     fields the arm did not write read back as their defaults.

const std = @import("std");

pub const slot = "t13-table-unions-table-arms";

pub const Error = error{
    Refused,
    InvalidValue,
};

pub const arm_count: u8 = 2;

const pick_id = fnv1a64("pick");
const count_id = fnv1a64("count");
const grade_id = fnv1a64("grade");
const flag_id = fnv1a64("flag");
const arm_ids = [_]u64{ fnv1a64("first"), fnv1a64("second") };

/// fnv1a64 (docs/SPEC-TABLES.md §5): the one hash every vocabulary takes.
fn fnv1a64(s: []const u8) u64 {
    var h: u64 = 0xcbf29ce484222325;
    for (s) |b| {
        h ^= b;
        h *%= 0x100000001b3;
    }
    return h;
}

fn readLe64(b: []const u8) u64 {
    var v: u64 = 0;
    var i: usize = 0;
    while (i < 8) : (i += 1) {
        v |= @as(u64, b[i]) << @intCast(8 * i);
    }
    return v;
}

fn readLe32(b: []const u8) u32 {
    var v: u32 = 0;
    var i: usize = 0;
    while (i < 4) : (i += 1) {
        v |= @as(u32, b[i]) << @intCast(8 * i);
    }
    return v;
}

/// The decoded payload of one selected table arm.
pub const Payload = struct {
    count: i32 = 0,
    grade: u8 = 0,
    flag: bool = false,
};

/// A decoded root: the selected arm (1-based) and its payload; arm 0 is None.
pub const Decoded = struct {
    arm: u8,
    payload: Payload,
};

/// The canonical wire for `pick = first`, Payload{ count = 42, grade = 5,
/// flag = false }. `flag` holds its declared default, so it is elided on the
/// wire and must read back as false.
pub const good_wire = [_]u8{
    0x01, 0x01, 0x0f, 0x02, 0x0d, 0x0a, 0x03, 0x04, 0x2a, 0x00, 0x00, 0x00,
    0x04, 0x06, 0x05, 0x00, 0x00, 0xd8, 0xbb, 0x13, 0xc5, 0x0d, 0xc4, 0x0b,
    0xbf, 0x41, 0x1d, 0x6f, 0x99, 0x7f, 0xed, 0xd7, 0x89, 0x74, 0xa2, 0x79,
    0x44, 0x8e, 0xe2, 0xe5, 0xb1, 0xd4, 0x8a, 0xc4, 0x77, 0x29, 0x9b, 0xa8,
    0x32, 0x04, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
};

/// The same wire with the selected arm's body cut short: the arm header claims
/// `L = 10` bytes but only three arrive before the root terminator.
const truncated_wire = [_]u8{
    0x01, 0x01, 0x0f, 0x02, 0x0d, 0x0a, 0x03, 0x04, 0x2a, 0x00, 0xd8, 0xbb,
    0x13, 0xc5, 0x0d, 0xc4, 0x0b, 0xbf, 0x41, 0x1d, 0x6f, 0x99, 0x7f, 0xed,
    0xd7, 0x89, 0x74, 0xa2, 0x79, 0x44, 0x8e, 0xe2, 0xe5, 0xb1, 0xd4, 0x8a,
    0xc4, 0x77, 0x29, 0x9b, 0xa8, 0x32, 0x04, 0x00, 0x00, 0x00, 0x00, 0x00,
    0x00, 0x00,
};

const Cursor = struct {
    b: []const u8,
    p: usize = 0,

    fn left(c: *const Cursor) usize {
        return c.b.len - c.p;
    }
    fn byte(c: *Cursor) Error!u8 {
        if (c.p >= c.b.len) return error.Refused;
        const x = c.b[c.p];
        c.p += 1;
        return x;
    }
    fn take(c: *Cursor, n: usize) Error![]const u8 {
        if (n > c.left()) return error.Refused;
        const s = c.b[c.p .. c.p + n];
        c.p += n;
        return s;
    }
    /// canonical unsigned LEB128, at most ten bytes (docs/SPEC-TABLES.md §3).
    fn leb(c: *Cursor) Error!u64 {
        var v: u64 = 0;
        var i: u32 = 0;
        while (true) : (i += 1) {
            const b = try c.byte();
            if (i == 9 and b > 1) return error.Refused;
            v |= @as(u64, b & 0x7f) << @intCast(7 * i);
            if (b & 0x80 == 0) {
                if (i > 0 and b == 0) return error.Refused;
                return v;
            }
            if (i == 9) return error.Refused;
        }
    }
};

const Ids = struct {
    buf: []const u8,
    start: usize,
    count: u64,

    fn at(ids: Ids, ref: u64) u64 {
        const off = ids.start + @as(usize, @intCast(ref - 1)) * 8;
        return readLe64(ids.buf[off..][0..8]);
    }
};

fn resolveArm(id: u64) u8 {
    for (arm_ids, 0..) |a, i| {
        if (a == id) return @intCast(i + 1);
    }
    return 0;
}

/// Skip a payload after its kind byte, for a field this reader does not name.
fn skip(c: *Cursor, kind: u8) Error!void {
    switch (kind) {
        1, 2, 6, 20, 25 => _ = try c.take(1),
        3, 7, 21, 26 => _ = try c.take(2),
        4, 8, 10, 22, 27 => _ = try c.take(4),
        5, 9, 11, 23, 28, 36 => _ = try c.take(8),
        18, 19, 24, 29 => _ = try c.take(16),
        12, 13, 14, 16, 31, 32 => {
            const l = try c.leb();
            _ = try c.take(@intCast(l));
        },
        15 => {
            const aref = try c.leb();
            if (aref != 0) {
                _ = try c.byte();
                const l = try c.leb();
                _ = try c.take(@intCast(l));
            }
        },
        17, 30 => _ = try c.leb(),
        else => return error.Refused,
    }
}

fn decodePayload(ids: Ids, body: []const u8) Error!Payload {
    var c = Cursor{ .b = body };
    var p = Payload{};
    while (true) {
        const ref = try c.leb();
        if (ref == 0) break;
        const kind = try c.byte();
        if (ref > ids.count) return error.Refused;
        const id = ids.at(ref);
        if (id == count_id) {
            if (kind != 4) return error.Refused;
            p.count = @bitCast(readLe32(try c.take(4)));
        } else if (id == grade_id) {
            if (kind != 6) return error.Refused;
            const g = try c.byte();
            if (g > 7) return error.Refused;
            p.grade = g;
        } else if (id == flag_id) {
            if (kind != 1) return error.Refused;
            const b = try c.byte();
            if (b > 1) return error.Refused;
            p.flag = b == 1;
        } else {
            try skip(&c, kind);
        }
    }
    return p;
}

/// Decode the demo root body and its union field.
pub fn decode(input: []const u8) Error!Decoded {
    if (input.len < 9) return error.Refused;
    if (input[0] != 1) return error.Refused;
    const count64 = readLe64(input[input.len - 8 ..]);
    if (count64 > 4096) return error.Refused;
    const n: usize = @intCast(count64);
    if (8 + 8 * n > input.len - 1) return error.Refused;
    const start = input.len - 8 - 8 * n;
    const ids = Ids{ .buf = input, .start = start, .count = count64 };

    var c = Cursor{ .b = input[1..start] };
    var result = Decoded{ .arm = 0, .payload = .{} };
    while (true) {
        const ref = try c.leb();
        if (ref == 0) break;
        const kind = try c.byte();
        if (ref > count64) return error.Refused;
        if (ids.at(ref) == pick_id) {
            if (kind != 15) return error.Refused;
            const arm_ref = try c.leb();
            if (arm_ref == 0) continue;
            // a union tag above the arm count is spelled on the wire as an arm
            // reference past the id table, which is framing damage
            if (arm_ref > count64) return error.Refused;
            const arm_kind = try c.byte();
            if (arm_kind != 13) return error.Refused;
            const l = try c.leb();
            const arm_body = try c.take(@intCast(l));
            const arm = resolveArm(ids.at(arm_ref));
            if (arm == 0) continue;
            result.arm = arm;
            result.payload = try decodePayload(ids, arm_body);
        } else {
            try skip(&c, kind);
        }
    }
    return result;
}

const Out = struct {
    buf: [64]u8 = undefined,
    len: usize = 0,

    fn put(o: *Out, v: u8) Error!void {
        if (o.len >= o.buf.len) return error.Refused;
        o.buf[o.len] = v;
        o.len += 1;
    }
    fn putLeb(o: *Out, v0: u64) Error!void {
        var v = v0;
        while (true) {
            const b: u8 = @intCast(v & 0x7f);
            v >>= 7;
            if (v == 0) {
                try o.put(b);
                return;
            }
            try o.put(b | 0x80);
        }
    }
    fn putSlice(o: *Out, s: []const u8) Error!void {
        for (s) |b| try o.put(b);
    }
    fn putLe64(o: *Out, v: u64) Error!void {
        var tmp: [8]u8 = undefined;
        std.mem.writeInt(u64, &tmp, v, .little);
        try o.putSlice(&tmp);
    }
    fn bytes(o: *const Out) []const u8 {
        return o.buf[0..o.len];
    }
};

const Writer = struct {
    ids: [6]u64 = undefined,
    id_count: usize = 0,

    fn intern(w: *Writer, id: u64) u64 {
        for (w.ids[0..w.id_count], 0..) |e, i| {
            if (e == id) return @intCast(i + 1);
        }
        w.ids[w.id_count] = id;
        w.id_count += 1;
        return @intCast(w.id_count);
    }
};

/// Re-encode a decoded root to the canonical bytes.
pub fn encode(d: Decoded) Error!Out {
    var w = Writer{};
    var o = Out{};
    try o.put(1);
    try o.putLeb(w.intern(pick_id));
    try o.put(15);
    if (d.arm == 0) {
        try o.putLeb(0);
    } else {
        if (d.arm > arm_count) return error.InvalidValue;
        try o.putLeb(w.intern(arm_ids[@as(usize, d.arm) - 1]));
        try o.put(13);
        var ab = Out{};
        try ab.putLeb(w.intern(count_id));
        try ab.put(4);
        var cnt: [4]u8 = undefined;
        std.mem.writeInt(i32, &cnt, d.payload.count, .little);
        try ab.putSlice(&cnt);
        if (d.payload.grade != 0) {
            try ab.putLeb(w.intern(grade_id));
            try ab.put(6);
            try ab.put(d.payload.grade);
        }
        if (d.payload.flag) {
            try ab.putLeb(w.intern(flag_id));
            try ab.put(1);
            try ab.put(1);
        }
        try ab.put(0);
        try o.putLeb(@intCast(ab.len));
        try o.putSlice(ab.bytes());
    }
    try o.put(0);
    for (w.ids[0..w.id_count]) |id| try o.putLe64(id);
    try o.putLe64(@intCast(w.id_count));
    return o;
}

/// The entry point: decode, verify every field, re-encode byte-identically.
pub fn run() Error!void {
    const d = try decode(&good_wire);
    if (d.arm != 1) return error.Refused;
    if (d.payload.count != 42) return error.Refused;
    if (d.payload.grade != 5) return error.Refused;
    if (d.payload.flag) return error.Refused;
    const o = try encode(d);
    if (!std.mem.eql(u8, o.bytes(), &good_wire)) return error.Refused;
}

test "t13 positive round-trip decodes, verifies and re-encodes byte-identically" {
    try run();
}

test "t13 the selected arm is built with declared defaults" {
    const d = try decode(&good_wire);
    try std.testing.expectEqual(@as(u8, 1), d.arm);
    try std.testing.expectEqual(@as(i32, 42), d.payload.count);
    try std.testing.expectEqual(@as(u8, 5), d.payload.grade);
    try std.testing.expectEqual(false, d.payload.flag);
}

test "t13 a tag above the arm count refuses" {
    var bad = good_wire;
    bad[3] = 5;
    try std.testing.expectError(error.Refused, decode(&bad));
}

test "t13 a truncated selected arm refuses" {
    try std.testing.expectError(error.Refused, decode(&truncated_wire));
}

test "t13 an out-of-contract tag is InvalidValue on the write side" {
    const d = Decoded{ .arm = 3, .payload = .{} };
    try std.testing.expectError(error.InvalidValue, encode(d));
}
