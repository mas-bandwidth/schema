//! Runtime slot t18-table-widening-evolution: pre-wired, unimplemented at base.
//! The feature card for this slot replaces `run` with the real surface.

const packet = @import("packet.zig");

pub const slot = "t18-table-widening-evolution";

pub fn run() error{UnimplementedSlot}!void {
    return error.UnimplementedSlot;
}

test "slot t18-table-widening-evolution refuses at base" {
    try @import("std").testing.expectError(error.UnimplementedSlot, run());
    _ = packet.bitsRequired(0, 1);
}
