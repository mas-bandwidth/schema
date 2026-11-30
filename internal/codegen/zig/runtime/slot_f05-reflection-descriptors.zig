//! Runtime slot f05-reflection-descriptors: pre-wired, unimplemented at base.
//! The feature card for this slot replaces `run` with the real surface.

const packet = @import("packet.zig");

pub const slot = "f05-reflection-descriptors";

pub fn run() error{UnimplementedSlot}!void {
    return error.UnimplementedSlot;
}

test "slot f05-reflection-descriptors refuses at base" {
    try @import("std").testing.expectError(error.UnimplementedSlot, run());
    _ = packet.bitsRequired(0, 1);
}
