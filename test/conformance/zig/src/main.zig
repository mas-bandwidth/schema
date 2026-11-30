//! Conformance driver skeleton for the Zig port.
//!
//! Usage: driver <packet.bin> <packet.bits>
//! Checks the golden pair the oracle pins (docs/PACKET-WIRE-ALGORITHM.md §6):
//! the .bin file is exactly CEIL8(bits) bytes, and the final byte's unused
//! bits are zero (the END rule). Prints one line:
//!   bytes=<n> bits=<logical bit count> ok
//! Exits 1 when the pair disagrees. Feature cards extend this driver to
//! decode and re-encode each type, requiring byte-identical output.

const std = @import("std");
const packet = @import("packet");

pub fn main(init: std.process.Init) !void {
    const alloc = init.gpa;
    const args = try init.minimal.args.toSlice(alloc);
    defer alloc.free(args);
    if (args.len != 3) {
        std.debug.print("usage: driver <packet.bin> <packet.bits>\n", .{});
        std.process.exit(2);
    }
    const data = std.Io.Dir.cwd().readFileAlloc(init.io, args[1], alloc, .limited(1 << 30)) catch |err| {
        std.debug.print("driver: cannot read {s}: {s}\n", .{ args[1], @errorName(err) });
        std.process.exit(1);
    };
    defer alloc.free(data);
    const bits_text = std.Io.Dir.cwd().readFileAlloc(init.io, args[2], alloc, .limited(1 << 20)) catch |err| {
        std.debug.print("driver: cannot read {s}: {s}\n", .{ args[2], @errorName(err) });
        std.process.exit(1);
    };
    defer alloc.free(bits_text);
    const bits = std.fmt.parseInt(i64, std.mem.trim(u8, bits_text, " \t\r\n"), 10) catch {
        std.debug.print("driver: {s} is not a decimal bit count\n", .{args[2]});
        std.process.exit(1);
    };
    const expected_bytes: i64 = @divTrunc(bits + 7, 8);
    if (expected_bytes != data.len) {
        std.debug.print("driver: {s} is {d} bytes but {d} bits need {d}\n", .{ args[1], data.len, bits, expected_bytes });
        std.process.exit(1);
    }
    // END rule: set the cursor at the logical end and check the padding.
    var r = packet.ReadStream.init(data, data.len);
    r.bits_read = bits;
    r.end() catch |err| {
        std.debug.print("driver: {s} fails END: {s}\n", .{ args[1], @errorName(err) });
        std.process.exit(1);
    };
    std.debug.print("bytes={d} bits={d} ok\n", .{ data.len, bits });
}
