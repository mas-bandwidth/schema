package zig

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mas-bandwidth/schema/v3/internal/slowtest"
	"github.com/mas-bandwidth/schema/v3/ir"
)

const slotRuntimeFile = "slot_t22-table-json-write.zig"

// TestSlot_Zig_T22TableJsonWrite covers both halves of the slot: the emitter
// emits the scalar JSON-write surface (checked in-process, no toolchain), and
// the runtime slot's own Zig tests byte-compare the canonical text (run under
// `zig test`, skipped when the toolchain is absent).
func TestSlot_Zig_T22TableJsonWrite(t *testing.T) {
	t.Parallel()

	// The emitter emits the scalar surface in declaration order.
	u := sampleJsonWriteUnit()
	surface, err := tableJsonWriteSurface(u)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"RootConfigWriteJson",
		`w.string("name")`,
		"w.intUnsigned(self.ticks, false)",
		"w.float(@floatCast(self.ratio))",
	} {
		if !strings.Contains(surface, want) {
			t.Errorf("surface missing %q:\n%s", want, surface)
		}
	}
	if err := emitTableJsonWrite(u); err != nil {
		t.Fatalf("emitTableJsonWrite: %v", err)
	}
	// A composite construct the emitter does not carry yet refuses by name.
	if err := emitTableJsonWrite(unitWithMap()); err == nil {
		t.Fatal("emitTableJsonWrite accepted a map field it cannot spell yet")
	}

	// The runtime slot's byte-compare tests, under the Zig test runner.
	slowtest.Program(t, "zig", "ZIG", "SCHEMA_REQUIRE_ZIG")
	Run(t, copyRuntime(t), slotRuntimeFile)
}

// TestSlot_Zig_T22TableJsonWriteNegativeControl proves the writer is live and
// the refusals are real: a clean temp-dir copy byte-compares, and a sabotaged
// copy (the non-finite-float refusal dropped) must go red.
func TestSlot_Zig_T22TableJsonWriteNegativeControl(t *testing.T) {
	t.Parallel()
	slowtest.Program(t, "zig", "ZIG", "SCHEMA_REQUIRE_ZIG")

	// Clean copy byte-compares: the writer writes the canonical text.
	Run(t, copyRuntime(t), slotRuntimeFile)

	// Sabotaged copy drops the non-finite-float refusal, so the refusal test
	// must fail. The negative control requires that failure.
	dir := copyRuntime(t)
	path := filepath.Join(dir, slotRuntimeFile)
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sabotaged := strings.Replace(string(src),
		"std.math.isNan(value) or std.math.isInf(value)", "false", 1)
	if sabotaged == string(src) {
		t.Fatal("sabotage did not apply: non-finite refusal line not found")
	}
	if err := os.WriteFile(path, []byte(sabotaged), 0o644); err != nil {
		t.Fatal(err)
	}
	runZigExpectFail(t, dir, slotRuntimeFile)
}

// copyRuntime writes the runtime slot file into a fresh temp dir so the test
// runner can build it in isolation.
func copyRuntime(t *testing.T) string {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("runtime", slotRuntimeFile))
	if err != nil {
		t.Fatalf("read runtime slot: %v", err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, slotRuntimeFile), src, 0o644); err != nil {
		t.Fatalf("write runtime slot: %v", err)
	}
	return dir
}

// runZigExpectFail runs `zig test` and requires a non-zero exit: the negative
// control's proof that the sabotaged writer is detected.
func runZigExpectFail(t *testing.T, dir string, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	script := ". \"$HOME/sdk/env.sh\" 2>/dev/null; exec zig \"$@\""
	full := append([]string{"test"}, args...)
	cmd := exec.CommandContext(ctx, "sh", append([]string{"-c", script, "zig"}, full...)...)
	cmd.Dir = dir
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("zig test in %s unexpectedly passed (the writer refused nothing):\n%s", dir, out)
	}
	t.Logf("zig test went red as required:\n%s", out)
}

// sampleJsonWriteUnit is one table with the scalar leaves of §16: a string, a
// 32-bit unsigned integer, and a float32.
func sampleJsonWriteUnit() *ir.Unit {
	return &ir.Unit{
		Package:    "demo",
		ProtocolId: 0x1234,
		Files: []*ir.File{{
			Base: "Demo",
			Tables: []*ir.Struct{{
				Name:    "RootConfig",
				IsTable: true,
				Fields: []*ir.Field{
					{Name: "name", Type: ir.FieldType{Kind: ir.TString, Size: 32}},
					{Name: "ticks", Type: ir.FieldType{Kind: ir.TInt, Width: 32}},
					{Name: "ratio", Type: ir.FieldType{Kind: ir.TFloat32, Width: 32}},
				},
			}},
		}},
	}
}

// unitWithMap holds a composite construct the t22 emitter refuses by name
// until the map slot lands.
func unitWithMap() *ir.Unit {
	return &ir.Unit{
		Package: "demo",
		Files: []*ir.File{{
			Base: "Demo",
			Tables: []*ir.Struct{{
				Name:    "Mapped",
				IsTable: true,
				Fields:  []*ir.Field{{Name: "m", Type: ir.FieldType{Kind: ir.TMap}}},
			}},
		}},
	}
}
