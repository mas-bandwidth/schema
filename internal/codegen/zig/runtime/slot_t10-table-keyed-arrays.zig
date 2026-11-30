//! Runtime slot t10-table-keyed-arrays: the enum-keyed array of the table wire
//! (docs/SPEC-TABLES.md §2.4, §3.2). A keyed array rides as its own kind, 16:
//! a byte of element kind, a LEB128 count of present slots, then per present
//! slot a key reference, an L, and L bytes of element. Keys are ranged values —
//! the key enum's variant ordinals, None = 0 never rides — so a key above the
//! extent is out of contract and a repeated key is damage.
//!
//! Self-contained over the foundation runtime: LEB128 is the table wire's one
//! count/length/index spelling (§3), canonical and 64-bit in capability.

const std = @import("std");

pub const slot = "t10-table-keyed-arrays";

/// The keyed array's failures. Refused is a corrupt or truncated wire (bad or
/// non-canonical LEB128, a repeated key, bytes left over inside a length);
/// InvalidValue is an out-of-contract value — a key of 0 (None never rides),
/// a key above the extent, a count above the extent, or an element kind that
/// is not the declared one.
pub const Error = error{
    Refused,
    InvalidValue,
};

/// The kind byte an enum-keyed array body opens with (docs/SPEC-TABLES.md §3).
pub const kind_keyed: u8 = 16;

/// Present is one present slot: the key (a ranged value in [1, max_keys]) and
/// the element's raw bytes.
pub const Present = struct {
    key: u64,
    value: []const u8,
};

// ---- LEB128 (docs/SPEC-TABLES.md §3) -------------------------------------

/// lebSize is the number of LEB128 bytes a value's canonical spelling takes.
pub fn lebSize(n: u64) usize {
    var v = n;
    var size: usize = 1;
    while (v >= 0x80) : (v >>= 7) {
        size += 1;
    }
    return size;
}

/// putLeb writes n's canonical LEB128 spelling and returns the bytes written.
pub fn putLeb(buf: []u8, n: u64) Error!usize {
    var v = n;
    var i: usize = 0;
    while (true) {
        if (i >= buf.len) return error.Refused;
        var b: u8 = @truncate(v & 0x7f);
        v >>= 7;
        if (v != 0) b |= 0x80;
        buf[i] = b;
        i += 1;
        if (v == 0) break;
    }
    return i;
}

/// getLeb reads one canonical LEB128 from buf at *pos, advancing *pos. A
/// truncated, oversized (over 10 bytes) or non-canonical spelling refuses.
pub fn getLeb(buf: []const u8, pos: *usize) Error!u64 {
    var result: u64 = 0;
    var shift: u6 = 0;
    var i: usize = 0;
    while (i < 10) : (i += 1) {
        if (pos.* >= buf.len) return error.Refused;
        const b = buf[pos.*];
        pos.* += 1;
        const group: u64 = b & 0x7f;
        if (i > 0 and group == 0) return error.Refused; // non-canonical zero group
        if (i == 9) {
            // The tenth byte holds at most the 64th value bit and must be last.
            if (group > 1) return error.Refused;
            if ((b & 0x80) != 0) return error.Refused;
            return result | (group << 63);
        }
        result |= group << shift;
        if ((b & 0x80) == 0) return result;
        shift += 7;
    }
    return error.Refused;
}

// ---- Keyed array body (docs/SPEC-TABLES.md §3.2) --------------------------

/// bodySize is the encoded body length: element kind, count, and per slot the
/// key reference, its L and its element bytes.
pub fn bodySize(element_kind: u8, present: []const Present) usize {
    var size: usize = 1 + lebSize(@intCast(present.len));
    for (present) |p| {
        size += lebSize(p.key) + lebSize(@intCast(p.value.len)) + p.value.len;
    }
    return size;
}

/// encodeBody writes the keyed body — element kind, count, then the triples —
/// and returns the bytes written. A key of 0 or above the extent is out of
/// contract (InvalidValue), as a writer refuses an unnameable key.
pub fn encodeBody(buf: []u8, element_kind: u8, max_keys: u64, present: []const Present) Error!usize {
    var w: usize = 0;
    if (buf.len < 1) return error.Refused;
    buf[w] = element_kind;
    w += 1;
    const count: u64 = @intCast(present.len);
    if (count > max_keys) return error.InvalidValue;
    w += try putLeb(buf[w..], count);
    for (present) |p| {
        if (p.key == 0 or p.key > max_keys) return error.InvalidValue;
        w += try putLeb(buf[w..], p.key);
        w += try putLeb(buf[w..], @intCast(p.value.len));
        if (w + p.value.len > buf.len) return error.Refused;
        @memcpy(buf[w..][0..p.value.len], p.value);
        w += p.value.len;
    }
    return w;
}

/// decodeBody reads the keyed body, placing each present slot into `present`
/// and returning the number placed. It refuses a kind mismatch, a count above
/// the extent, a key of 0 or above the extent, a repeated key, a triple that
/// runs past the body, or bytes left over after the count's triples.
pub fn decodeBody(buf: []const u8, element_kind: u8, max_keys: u64, present: []Present) Error!usize {
    if (buf.len < 1) return error.Refused;
    if (buf[0] != element_kind) return error.InvalidValue;
    var pos: usize = 1;
    const count = try getLeb(buf, &pos);
    if (count > max_keys) return error.InvalidValue;
    const count_n: usize = @intCast(count);
    if (count_n > present.len) return error.Refused;
    var n: usize = 0;
    while (n < count_n) : (n += 1) {
        const key = try getLeb(buf, &pos);
        if (key == 0 or key > max_keys) return error.InvalidValue;
        var j: usize = 0;
        while (j < n) : (j += 1) {
            if (present[j].key == key) return error.Refused; // repeated key
        }
        const len = try getLeb(buf, &pos);
        if (len > @as(u64, @intCast(buf.len - pos))) return error.Refused;
        const len_n: usize = @intCast(len);
        present[n] = .{ .key = key, .value = buf[pos .. pos + len_n] };
        pos += len_n;
    }
    if (pos != buf.len) return error.Refused; // bytes left over inside the body
    return count_n;
}

/// encodeFrame writes the whole construct: kind byte 16, the body's L, then the
/// body. It returns the bytes written.
pub fn encodeFrame(buf: []u8, element_kind: u8, max_keys: u64, present: []const Present) Error!usize {
    if (buf.len < 1) return error.Refused;
    buf[0] = kind_keyed;
    var w: usize = 1;
    const body = bodySize(element_kind, present);
    w += try putLeb(buf[w..], @intCast(body));
    w += try encodeBody(buf[w..], element_kind, max_keys, present);
    return w;
}

/// decodeFrame reads the whole construct and returns the number of present
/// slots placed into `present`.
pub fn decodeFrame(buf: []const u8, element_kind: u8, max_keys: u64, present: []Present) Error!usize {
    if (buf.len < 1) return error.Refused;
    if (buf[0] != kind_keyed) return error.InvalidValue;
    var pos: usize = 1;
    const len = try getLeb(buf, &pos);
    if (len > @as(u64, @intCast(buf.len - pos))) return error.Refused;
    const len_n: usize = @intCast(len);
    if (pos + len_n != buf.len) return error.Refused;
    return decodeBody(buf[pos .. pos + len_n], element_kind, max_keys, present);
}

/// frameOf lays a raw body behind the kind byte and its L, for the refusal
/// vectors: kind 16, L = body.len, then the body bytes.
fn frameOf(buf: []u8, body: []const u8) Error!usize {
    if (buf.len < 1) return error.Refused;
    buf[0] = kind_keyed;
    const l = try putLeb(buf[1..], @intCast(body.len));
    if (1 + l + body.len > buf.len) return error.Refused;
    @memcpy(buf[1 + l ..][0..body.len], body);
    return 1 + l + body.len;
}

// ---- The slot's corpus and self-check -------------------------------------

// `[Slot]int32` from the map corpus (tables/maps/Slots.schema): two variants,
// i32 element (kind 4), keys are the ordinals 1 and 2.
const keyed_max: u64 = 2;
const elem_kind_i32: u8 = 4;
const alpha_value = [_]u8{ 0x0a, 0x00, 0x00, 0x00 }; // 10
const beta_value = [_]u8{ 0x14, 0x00, 0x00, 0x00 }; // 20

fn fullPresent() [2]Present {
    return .{
        .{ .key = 1, .value = alpha_value[0..] },
        .{ .key = 2, .value = beta_value[0..] },
    };
}

/// run is the slot's entry point: it executes the positive round-trip and the
/// refusal cases and returns an error on any failure.
pub fn run() Error!void {
    const present = fullPresent();
    var buf: [64]u8 = undefined;
    const n = try encodeFrame(&buf, elem_kind_i32, keyed_max, &present);
    const expected = [_]u8{
        0x10, 0x0e, 0x04, 0x02, // kind 16, L = 14, element kind 4, count 2
        0x01, 0x04, 0x0a, 0x00, 0x00, 0x00, // key 1, L 4, 10
        0x02, 0x04, 0x14, 0x00, 0x00, 0x00, // key 2, L 4, 20
    };
    if (!std.mem.eql(u8, buf[0..n], &expected)) return error.Refused;

    var decoded: [2]Present = undefined;
    const m = try decodeFrame(buf[0..n], elem_kind_i32, keyed_max, &decoded);
    if (m != 2) return error.Refused;
    if (decoded[0].key != 1 or !std.mem.eql(u8, decoded[0].value, alpha_value[0..])) return error.Refused;
    if (decoded[1].key != 2 or !std.mem.eql(u8, decoded[1].value, beta_value[0..])) return error.Refused;

    // Re-encode byte-identically.
    var buf2: [64]u8 = undefined;
    const n2 = try encodeFrame(&buf2, elem_kind_i32, keyed_max, &decoded);
    if (n2 != n or !std.mem.eql(u8, buf2[0..n2], buf[0..n])) return error.Refused;

    // Key above range: out of contract on write and on read.
    const over = [_]Present{.{ .key = 3, .value = alpha_value[0..] }};
    if (encodeFrame(&buf, elem_kind_i32, keyed_max, &over)) |_| {
        return error.Refused;
    } else |e| {
        if (e != error.InvalidValue) return error.Refused;
    }
    const ka_body = [_]u8{ 0x04, 0x01, 0x03, 0x01, 0x2a }; // key 3 above extent 2
    var ka: [64]u8 = undefined;
    const ka_n = try frameOf(&ka, &ka_body);
    if (decodeFrame(ka[0..ka_n], elem_kind_i32, keyed_max, &decoded)) |_| {
        return error.Refused;
    } else |e| {
        if (e != error.InvalidValue) return error.Refused;
    }

    // Repeated key is damage: refused on read.
    const dup_body = [_]u8{
        0x04, 0x02, // element kind 4, count 2
        0x01, 0x01, 0x2a, // key 1, L 1, value 0x2a
        0x01, 0x01, 0x2b, // key 1 again — repeated
    };
    var dup: [64]u8 = undefined;
    const dup_n = try frameOf(&dup, &dup_body);
    if (decodeFrame(dup[0..dup_n], elem_kind_i32, keyed_max, &decoded)) |_| {
        return error.Refused;
    } else |e| {
        if (e != error.Refused) return error.Refused;
    }

    // A truncated element refuses.
    const trunc_body = [_]u8{ 0x04, 0x01, 0x01, 0x04, 0x0a, 0x00 }; // L says 4, only 2 bytes
    var trunc: [64]u8 = undefined;
    const trunc_n = try frameOf(&trunc, &trunc_body);
    if (decodeFrame(trunc[0..trunc_n], elem_kind_i32, keyed_max, &decoded)) |_| {
        return error.Refused;
    } else |e| {
        if (e != error.Refused) return error.Refused;
    }
}

test "slot t10 keyed arrays run() passes" {
    try run();
}

test "keyed array round-trips byte-identically" {
    const present = fullPresent();
    var buf: [64]u8 = undefined;
    const n = try encodeFrame(&buf, elem_kind_i32, keyed_max, &present);
    const expected = [_]u8{
        0x10, 0x0e, 0x04, 0x02,
        0x01, 0x04, 0x0a, 0x00, 0x00, 0x00,
        0x02, 0x04, 0x14, 0x00, 0x00, 0x00,
    };
    try std.testing.expectEqualSlices(u8, &expected, buf[0..n]);

    var decoded: [2]Present = undefined;
    const m = try decodeFrame(buf[0..n], elem_kind_i32, keyed_max, &decoded);
    try std.testing.expectEqual(@as(usize, 2), m);
    try std.testing.expectEqual(@as(u64, 1), decoded[0].key);
    try std.testing.expectEqualSlices(u8, alpha_value[0..], decoded[0].value);
    try std.testing.expectEqual(@as(u64, 2), decoded[1].key);
    try std.testing.expectEqualSlices(u8, beta_value[0..], decoded[1].value);

    var buf2: [64]u8 = undefined;
    const n2 = try encodeFrame(&buf2, elem_kind_i32, keyed_max, &decoded);
    try std.testing.expectEqual(n, n2);
    try std.testing.expectEqualSlices(u8, buf[0..n], buf2[0..n2]);
}

test "keyed array refusals: key above range, repeated key, truncation" {
    var buf: [64]u8 = undefined;
    var decoded: [2]Present = undefined;

    // A key above the extent is out of contract on write and on read.
    const over = [_]Present{.{ .key = 3, .value = alpha_value[0..] }};
    try std.testing.expectError(error.InvalidValue, encodeFrame(&buf, elem_kind_i32, keyed_max, &over));

    const ka_body = [_]u8{ 0x04, 0x01, 0x03, 0x01, 0x2a };
    var ka: [64]u8 = undefined;
    const ka_n = try frameOf(&ka, &ka_body);
    try std.testing.expectError(error.InvalidValue, decodeFrame(ka[0..ka_n], elem_kind_i32, keyed_max, &decoded));

    // A repeated key is damage.
    const dup_body = [_]u8{ 0x04, 0x02, 0x01, 0x01, 0x2a, 0x01, 0x01, 0x2b };
    var dup: [64]u8 = undefined;
    const dup_n = try frameOf(&dup, &dup_body);
    try std.testing.expectError(error.Refused, decodeFrame(dup[0..dup_n], elem_kind_i32, keyed_max, &decoded));

    // A truncated element refuses.
    const trunc_body = [_]u8{ 0x04, 0x01, 0x01, 0x04, 0x0a, 0x00 };
    var trunc: [64]u8 = undefined;
    const trunc_n = try frameOf(&trunc, &trunc_body);
    try std.testing.expectError(error.Refused, decodeFrame(trunc[0..trunc_n], elem_kind_i32, keyed_max, &decoded));
}

test "leb128 is canonical and 64-bit capable" {
    var buf: [16]u8 = undefined;
    const n = try putLeb(&buf, 300); // 0xac 0x02
    try std.testing.expectEqual(@as(usize, 2), n);
    try std.testing.expectEqualSlices(u8, &.{ 0xac, 0x02 }, buf[0..n]);
    var pos: usize = 0;
    try std.testing.expectEqual(@as(u64, 300), try getLeb(buf[0..n], &pos));
    try std.testing.expectEqual(@as(usize, 2), pos);

    // Non-canonical zero group refuses.
    const bad = [_]u8{ 0x80, 0x00 };
    pos = 0;
    try std.testing.expectError(error.Refused, getLeb(&bad, &pos));
}
