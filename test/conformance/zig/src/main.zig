//! Conformance driver skeleton for the Zig port.
//!
//! Usage: driver <file>
//! Reads <file> as a sequence of LEB128 length-prefixed frames (the shape
//! length-prefixed wire values take) and prints one line:
//!   frames=<n> bytes=<total payload bytes> crc32c=<8 hex digits>
//! Exits 1 with the wire error on stderr when the file does not parse.
//! Feature cards replace the frame walk with the tables driver contract
//! (test/conformance/README.md) against testdata/conformance/tables.

const std = @import("std");
const wire = @import("wire");

pub fn main(init: std.process.Init) !void {
    const alloc = init.gpa;
    const args = try init.minimal.args.toSlice(alloc);
    defer alloc.free(args);
    if (args.len != 2) {
        std.debug.print("usage: driver <file>\n", .{});
        std.process.exit(2);
    }
    const data = std.Io.Dir.cwd().readFileAlloc(init.io, args[1], alloc, .limited(1 << 30)) catch |err| {
        std.debug.print("driver: cannot read {s}: {s}\n", .{ args[1], @errorName(err) });
        std.process.exit(1);
    };
    defer alloc.free(data);
    var r = wire.Reader.init(data);
    var frames: usize = 0;
    var payload: usize = 0;
    while (r.remaining() > 0) {
        const frame = r.readLengthPrefixed() catch |err| {
            std.debug.print("driver: {s} at byte {d}\n", .{ @errorName(err), r.pos });
            std.process.exit(1);
        };
        frames += 1;
        payload += frame.len;
    }
    std.debug.print("frames={d} bytes={d} crc32c={x:0>8}\n", .{ frames, payload, wire.crc32c(data) });
}
