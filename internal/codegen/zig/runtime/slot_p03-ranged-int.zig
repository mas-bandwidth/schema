//! Runtime slot p03-ranged-int. Trusted-driver surface (addendum proposal):
//! typed decode/encode entrypoints called by the referee-owned driver.
const packet = @import("packet.zig");
pub const slot = "p03-ranged-int";
pub const DecodeOut = struct { integer: i128, bits: u16 };
pub const EncodeOut = struct { len: usize, bits: u16 };
pub fn decode(min: i128, max: i128, bytes: []const u8) error{Wire}!DecodeOut {
    _ = min; _ = max; _ = bytes;
    return error.Wire;
}
pub fn encode(min: i128, max: i128, value: i128, out: []u8) error{Range}!EncodeOut {
    _ = min; _ = max; _ = value; _ = out;
    return error.Range;
}
pub fn run() error{UnimplementedSlot}!void { return error.UnimplementedSlot; }
