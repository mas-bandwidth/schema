const std = @import("std");

pub fn build(b: *std.Build) void {
    const target = b.standardTargetOptions(.{});
    const optimize = b.standardOptimizeOption(.{});

    const wire = b.addModule("wire", .{
        .root_source_file = b.path("src/wire.zig"),
        .target = target,
        .optimize = optimize,
    });

    const exe = b.addExecutable(.{
        .name = "driver",
        .root_module = b.createModule(.{
            .root_source_file = b.path("src/main.zig"),
            .target = target,
            .optimize = optimize,
            .imports = &.{.{ .name = "wire", .module = wire }},
        }),
    });
    b.installArtifact(exe);

    const tests = b.addTest(.{ .root_module = wire });
    const run_tests = b.addRunArtifact(tests);
    const test_step = b.step("test", "Run wire primitive unit tests");
    test_step.dependOn(&run_tests.step);
}
