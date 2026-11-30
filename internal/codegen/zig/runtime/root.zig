//! Zig runtime root for the schema port: the packet codec plus the 36
//! pre-wired feature slots. Every slot compiles at base and refuses with
//! error.UnimplementedSlot until its card lands.

pub const packet = @import("packet.zig");

pub const Refused = error.Refused;
pub const InvalidValue = error.InvalidValue;
pub const UnimplementedSlot = error.UnimplementedSlot;

pub const Surface = enum { packet, table, fixed };

pub const slots = struct {
    pub const p01 = @import("slot_p01-const-enum-flags.zig");
    pub const p02 = @import("slot_p02-int-bits.zig");
    pub const p03 = @import("slot_p03-ranged-int.zig");
    pub const p04 = @import("slot_p04-floats-compressed.zig");
    pub const p05 = @import("slot_p05-int128-fixed.zig");
    pub const p06 = @import("slot_p06-strings-bytes.zig");
    pub const p07 = @import("slot_p07-packet-arrays.zig");
    pub const p08 = @import("slot_p08-packet-structs-unions.zig");
    pub const t01 = @import("slot_t01-table-scalars.zig");
    pub const t02 = @import("slot_t02-table-floats.zig");
    pub const t03 = @import("slot_t03-table-int128-fixed.zig");
    pub const t04 = @import("slot_t04-table-strings-bytes.zig");
    pub const t05 = @import("slot_t05-table-blobs.zig");
    pub const t06 = @import("slot_t06-table-by-value-pointers.zig");
    pub const t07 = @import("slot_t07-table-fixed-counted-arrays.zig");
    pub const t08 = @import("slot_t08-table-unbounded-lists.zig");
    pub const t09 = @import("slot_t09-table-pointer-lists.zig");
    pub const t10 = @import("slot_t10-table-keyed-arrays.zig");
    pub const t11 = @import("slot_t11-table-maps.zig");
    pub const t12 = @import("slot_t12-table-optionals.zig");
    pub const t13 = @import("slot_t13-table-unions-table-arms.zig");
    pub const t14 = @import("slot_t14-table-unions-any-arm.zig");
    pub const t15 = @import("slot_t15-table-packet-types.zig");
    pub const t16 = @import("slot_t16-table-64bit-id-vocab.zig");
    pub const t17 = @import("slot_t17-table-defaults-renames.zig");
    pub const t18 = @import("slot_t18-table-widening-evolution.zig");
    pub const t19 = @import("slot_t19-table-retain-unknown.zig");
    pub const t20 = @import("slot_t20-table-message-form.zig");
    pub const t21 = @import("slot_t21-table-json-read.zig");
    pub const t22 = @import("slot_t22-table-json-write.zig");
    pub const f01 = @import("slot_f01-fixed-form-core.zig");
    pub const f02 = @import("slot_f02-fixed-form-evolution.zig");
    pub const f03 = @import("slot_f03-block-form.zig");
    pub const f04 = @import("slot_f04-cook-form.zig");
    pub const f05 = @import("slot_f05-reflection-descriptors.zig");
    pub const f06 = @import("slot_f06-cards-table.zig");
};

test {
    _ = packet;
    _ = slots;
}

test "all 36 slots refuse at base" {
    const testing = @import("std").testing;
    const files = [_][]const u8{ "slot_p01-const-enum-flags.zig", "slot_p02-int-bits.zig", "slot_p03-ranged-int.zig", "slot_p04-floats-compressed.zig", "slot_p05-int128-fixed.zig", "slot_p06-strings-bytes.zig", "slot_p07-packet-arrays.zig", "slot_p08-packet-structs-unions.zig", "slot_t01-table-scalars.zig", "slot_t02-table-floats.zig", "slot_t03-table-int128-fixed.zig", "slot_t04-table-strings-bytes.zig", "slot_t05-table-blobs.zig", "slot_t06-table-by-value-pointers.zig", "slot_t07-table-fixed-counted-arrays.zig", "slot_t08-table-unbounded-lists.zig", "slot_t09-table-pointer-lists.zig", "slot_t10-table-keyed-arrays.zig", "slot_t11-table-maps.zig", "slot_t12-table-optionals.zig", "slot_t13-table-unions-table-arms.zig", "slot_t14-table-unions-any-arm.zig", "slot_t15-table-packet-types.zig", "slot_t16-table-64bit-id-vocab.zig", "slot_t17-table-defaults-renames.zig", "slot_t18-table-widening-evolution.zig", "slot_t19-table-retain-unknown.zig", "slot_t20-table-message-form.zig", "slot_t21-table-json-read.zig", "slot_t22-table-json-write.zig", "slot_f01-fixed-form-core.zig", "slot_f02-fixed-form-evolution.zig", "slot_f03-block-form.zig", "slot_f04-cook-form.zig", "slot_f05-reflection-descriptors.zig", "slot_f06-cards-table.zig" };
    inline for (files) |file| {
        try testing.expectError(error.UnimplementedSlot, @import(file).run());
    }
}
