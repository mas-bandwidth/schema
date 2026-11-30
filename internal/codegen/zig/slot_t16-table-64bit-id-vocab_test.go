package zig

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/mas-bandwidth/schema/v3/internal/check"
	"github.com/mas-bandwidth/schema/v3/internal/parser"
	"github.com/mas-bandwidth/schema/v3/ir"
)

// corpus is the shared vocabulary vectors the card executes via Run: the
// 128-wide and 256-wide id tables of docs/SPEC-TABLES.md §3.3's message corpus.
var corpus = []struct {
	name   string
	schema string
}{
	{"vocab", "tables/vocab/Vocab.schema"},
	{"vocab9", "tables/vocab9/Vocab9.schema"},
}

// TestSlot_Zig_T16Table64bitIdVocab is the slot's card test. It generates the
// 64-bit id vocabulary for each corpus unit, then runs the shared driver under
// zig's test runner: decode -> verify every id resolves to its slot -> re-encode
// byte-identical, and the two refusal cases (a reference past the vocabulary
// end, and an id colliding only in the low 32 bits).
func TestSlot_Zig_T16Table64bitIdVocab(t *testing.T) {
	t.Parallel()
	zigBinary(t)
	for _, entry := range corpus {
		entry := entry
		t.Run(entry.name, func(t *testing.T) {
			t.Parallel()
			u := loadUnit(t, schemaPath(t, entry.schema))
			surface := emitVocab(t, u)
			dir := t.TempDir()
			writeFile(t, dir, "t16_vocab.zig", surface)
			copyRuntime(t, dir)
			writeFile(t, dir, "t16_probe.zig", t16ProbeZig)
			Run(t, dir, "t16_probe.zig")
		})
	}
}

// TestSlot_Zig_T16Table64bitIdVocabNegativeControl plants a nonexistent id
// sharing the low 32 bits of a valid id and requires the codec to refuse it.
// The probe PASSES only under a truncating codec, so the harness requires zig's
// test runner to FAIL; a reader that folded ids to 32 bits would go green here.
func TestSlot_Zig_T16Table64bitIdVocabNegativeControl(t *testing.T) {
	t.Parallel()
	u := loadUnit(t, schemaPath(t, "tables/vocab/Vocab.schema"))
	surface := emitVocab(t, u)
	dir := t.TempDir()
	writeFile(t, dir, "t16_vocab.zig", surface)
	copyRuntime(t, dir)
	writeFile(t, dir, "negative_probe.zig", t16NegativeProbeZig)
	out, err := runZig(t, dir, "negative_probe.zig")
	if err == nil {
		t.Fatalf("the collider id resolved: ids are being truncated to 32 bits\n%s", out)
	}
	if !strings.Contains(out, "collider refused") {
		t.Fatalf("negative control failed for the wrong reason (want the collider refusal):\n%s", out)
	}
}

// emitVocab emits the unit's surface and returns it, serialised across the
// package-level surface variable the pre-wired hook writes.
func emitVocab(t *testing.T, u *ir.Unit) string {
	t.Helper()
	table64bitIdVocabMu.Lock()
	defer table64bitIdVocabMu.Unlock()
	if err := emitTable64bitIdVocab(u); err != nil {
		t.Fatalf("emitTable64bitIdVocab: %v", err)
	}
	return table64bitIdVocabZig
}

// loadUnit parses and checks one schema file into a unit, without the compiler
// target (whose zig registration would be an import cycle).
func loadUnit(t *testing.T, path string) *ir.Unit {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f, perrs := parser.Parse(path, data)
	if len(perrs) > 0 {
		t.Fatalf("parse %s: %v", path, perrs[0])
	}
	u, cerrs := check.Unit([]check.SourceFile{{
		Path:  path,
		Name:  filepath.Base(path),
		Base:  strings.TrimSuffix(filepath.Base(path), ".schema"),
		Bytes: data,
		AST:   f,
	}})
	if len(cerrs) > 0 {
		t.Fatalf("check %s: %v", path, cerrs[0])
	}
	return u
}

// schemaPath resolves a schema path relative to the repository root, found from
// this file's own location.
func schemaPath(t *testing.T, rel string) string {
	t.Helper()
	return filepath.Join(repoRoot(t), filepath.FromSlash(rel))
}

// repoRoot is the repository root, three levels above this package.
func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller")
	}
	return filepath.Join(filepath.Dir(file), "..", "..", "..")
}

// copyRuntime copies the pre-wired runtime slot beside the generated surface so
// the driver can import it by name.
func copyRuntime(t *testing.T, dir string) {
	t.Helper()
	src := filepath.Join(repoRoot(t), "internal", "codegen", "zig", "runtime", "slot_t16-table-64bit-id-vocab.zig")
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, dir, "slot_t16-table-64bit-id-vocab.zig", string(data))
}

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// zigBinary resolves the zig toolchain, and skips the card when it is absent
// (the standard: never skip when the toolchain is present, never fail when it
// is not).
func zigBinary(t *testing.T) string {
	t.Helper()
	if p, err := exec.LookPath("zig"); err == nil {
		return p
	}
	if os.Getenv("SCHEMA_REQUIRE_CORPUS") != "" {
		t.Fatalf("SCHEMA_REQUIRE_CORPUS is set and no zig is on this bench (not on PATH)")
	}
	t.Skip("no zig toolchain on this bench (not on PATH); see docs/PORT-ZIG.md")
	return ""
}

// runZig runs `zig test` in dir and returns its combined output and error,
// without the Run helper's fail-on-error, so the negative control can require
// a failure.
func runZig(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	zig := zigBinary(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	full := append([]string{"test"}, args...)
	cmd := exec.CommandContext(ctx, zig, full...)
	cmd.Dir = dir
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// t16ProbeZig is the shared corpus driver, generic over the generated surface.
const t16ProbeZig = `//! t16-table-64bit-id-vocab corpus driver: the shared vectors over the
//! generated vocabulary and the runtime codec.
const std = @import("std");
const vocab = @import("t16_vocab.zig");
const codec = @import("slot_t16-table-64bit-id-vocab.zig");

test "round-trip: decode, verify, re-encode byte-identical" {
    var buf: [(vocab.ids.len + 1) * 8]u8 = undefined;
    const n = try codec.encode(&vocab.ids, &buf);
    var out: [vocab.ids.len]u64 = undefined;
    const got = try codec.decode(buf[0..n], &out);
    try std.testing.expectEqualSlices(u64, &vocab.ids, got);
    for (got, 0..) |id, i| {
        try std.testing.expectEqual(@as(?usize, i), codec.resolve(got, id));
    }
    var buf2: [(vocab.ids.len + 1) * 8]u8 = undefined;
    const n2 = try codec.encode(got, &buf2);
    try std.testing.expectEqualSlices(u8, buf[0..n], buf2[0..n2]);
}

test "refusals: past the end and low-32 collision" {
    try std.testing.expectError(error.Refused, codec.refAt(&vocab.ids, vocab.ids.len + 1));
    try std.testing.expectError(error.Refused, codec.refAt(&vocab.ids, 0));
    try std.testing.expectError(error.Refused, codec.mustResolve(&vocab.ids, vocab.collider));
}
`

// t16NegativeProbeZig is the negative-control probe: it passes only when the
// collider is (wrongly) resolved, so the harness requires it to fail.
const t16NegativeProbeZig = `//! Negative control: a reader that truncated ids to 32 bits would resolve the
//! collider to ids[0]'s slot. This test passes only under that truncating bug,
//! so the harness requires it to fail.
const std = @import("std");
const vocab = @import("t16_vocab.zig");
const codec = @import("slot_t16-table-64bit-id-vocab.zig");

test "the collider must be refused" {
    const idx = codec.resolve(&vocab.ids, vocab.collider);
    if (idx == null) {
        std.debug.print("t16 negative control: collider refused\n", .{});
        return error.Refused;
    }
}
`
