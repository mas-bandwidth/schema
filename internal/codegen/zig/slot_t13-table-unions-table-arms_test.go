package zig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/internal/check"
	"github.com/mas-bandwidth/schema/v3/internal/parser"
	"github.com/mas-bandwidth/schema/v3/internal/slowtest"
	"github.com/mas-bandwidth/schema/v3/ir"
)

// armDemoSchema is the shared corpus shape in miniature: a union whose arms
// are tables, held by a root table.
const armDemoSchema = `package armdemo
table Payload {
    count int32
    grade uint8 | min = 0, max = 7
    flag  bool
}
union Choice {
    first  Payload
    second Payload
}
table Root {
    pick Choice
}
`

// armDemoUnit parses and checks the demo schema to its IR unit.
func armDemoUnit(t *testing.T) *ir.Unit {
	t.Helper()
	f, perrs := parser.Parse("armdemo.schema", []byte(armDemoSchema))
	if len(perrs) > 0 {
		t.Fatalf("parse: %v", perrs[0])
	}
	u, errs := check.Unit([]check.SourceFile{{
		Path:  "armdemo.schema",
		Name:  "armdemo.schema",
		Base:  "armdemo",
		Bytes: []byte(armDemoSchema),
		AST:   f,
	}})
	if len(errs) > 0 {
		t.Fatalf("the probe unit is refused: %v", errs)
	}
	return u
}

// TestSlot_Zig_T13TableUnionsTableArms holds the emitter surface to the
// declaration and runs the runtime's round-trip and refusal vectors through
// zig's test runner.
func TestSlot_Zig_T13TableUnionsTableArms(t *testing.T) {
	t.Parallel()

	u := armDemoUnit(t)
	if len(u.TableUnions) != 1 || u.TableUnions["Choice"] == nil {
		t.Fatalf("Choice must be a table union with a table arm; got %v", u.TableUnions)
	}
	if err := emitTableUnionsTableArms(u); err != nil {
		t.Fatalf("emitTableUnionsTableArms: %v", err)
	}
	src, err := tableUnionsTableArmsSource(u)
	if err != nil {
		t.Fatalf("tableUnionsTableArmsSource: %v", err)
	}
	for _, want := range []string{
		"ChoiceType", "None = 0", "first = 1", "second = 2", "Max = 2",
		"0xb1e5e28e4479a274", // fnv1a64("count")
		"0x32a89b2977c48ad4", // fnv1a64("grade")
		"0xd5f2d079088c0b17", // fnv1a64("flag")
	} {
		if !strings.Contains(src, want) {
			t.Errorf("emitted surface is missing %q:\n%s", want, src)
		}
	}

	slowtest.Tool(t, "zig")
	runDir := t.TempDir()
	writeRuntimeSlot(t, runDir)
	Run(t, runDir, "slot_t13-table-unions-table-arms.zig")
}

// TestSlot_Zig_T13TableUnionsTableArmsNegativeControl sets the union tag one
// above the arm count in a temp copy of the wire and requires the read to
// refuse.
func TestSlot_Zig_T13TableUnionsTableArmsNegativeControl(t *testing.T) {
	t.Parallel()

	slowtest.Tool(t, "zig")
	dir := t.TempDir()
	writeRuntimeSlot(t, dir)
	const negativeControl = `const t13 = @import("slot_t13-table-unions-table-arms.zig");
const std = @import("std");

test "negative control: tag arm_count+1 in a temp copy refuses" {
    var bad = t13.good_wire;
    bad[3] = 5; // arm reference one past the id table = tag above arm count
    try std.testing.expectError(error.Refused, t13.decode(&bad));
}
`
	if err := os.WriteFile(filepath.Join(dir, "negative_control.zig"), []byte(negativeControl), 0o644); err != nil {
		t.Fatal(err)
	}
	Run(t, dir, "negative_control.zig")
}

// writeRuntimeSlot copies the runtime slot file beside the driver, so the
// driver can import it and the test never mutates the checked-in runtime.
func writeRuntimeSlot(t *testing.T, dir string) {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("runtime", "slot_t13-table-unions-table-arms.zig"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "slot_t13-table-unions-table-arms.zig"), src, 0o644); err != nil {
		t.Fatal(err)
	}
}
