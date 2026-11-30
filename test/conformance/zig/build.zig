const std = @import("std");

pub fn build(b: *std.Build) void {
    const target = b.standardTargetOptions(.{});
    const optimize = b.standardOptimizeOption(.{});

    const packet = b.addModule("packet", .{
        .root_source_file = b.path("src/packet.zig"),
        .target = target,
        .optimize = optimize,
    });

    const exe = b.addExecutable(.{
        .name = "driver",
        .root_module = b.createModule(.{
            .root_source_file = b.path("src/main.zig"),
            .target = target,
            .optimize = optimize,
            .imports = &.{.{ .name = "packet", .module = packet }},
        }),
    });
    b.installArtifact(exe);

    const tests = b.addTest(.{ .root_module = packet });
    const run_tests = b.addRunArtifact(tests);
    const test_step = b.step("test", "Run packet wire unit tests");
    test_step.dependOn(&run_tests.step);
}
