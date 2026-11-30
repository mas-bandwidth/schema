//! Runtime slot t15-table-packet-types: pre-wired, unimplemented at base.
//! The feature card for this slot replaces `run` with the real surface.

const packet = @import("packet.zig");

pub const slot = "t15-table-packet-types";

pub fn run() error{UnimplementedSlot}!void {
    return error.UnimplementedSlot;
}

test "slot t15-table-packet-types refuses at base" {
    try @import("std").testing.expectError(error.UnimplementedSlot, run());
    _ = packet.bitsRequired(0, 1);
}
