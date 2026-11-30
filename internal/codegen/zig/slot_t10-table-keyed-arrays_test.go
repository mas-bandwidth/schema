package zig

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// TestSlot_Zig_T10TableKeyedArrays is the slot's card test: the emitter renders
// the unit's keyed arrays, and (when the Zig toolchain is present) the runtime
// slot's own `zig test` proves the byte-identical round-trip and the refusals.
func TestSlot_Zig_T10TableKeyedArrays(t *testing.T) {
	t.Parallel()

	u := keyedTestUnit()
	surface, err := tableKeyedArraysSurface(u)
	if err != nil {
		t.Fatalf("tableKeyedArraysSurface: %v", err)
	}
	if err := emitTableKeyedArrays(u); err != nil {
		t.Fatalf("emitTableKeyedArrays: %v", err)
	}
	for _, want := range []string{
		"pub const Slot = enum",
		"Alpha = 1",
		"Beta = 2",
		"element_kind: u8 = 4",  // Slots.seats: [Slot]int32
		"element_kind: u8 = 13", // Depth.keyed: [Slot]Squad
		"max_keys: u64 = 2",
		"Depth.keyed",
		"Slots.seats",
	} {
		if !strings.Contains(surface, want) {
			t.Errorf("emitted surface missing %q:\n%s", want, surface)
		}
	}

	if !zigAvailable() {
		t.Skip("zig toolchain not present")
	}
	dir := t.TempDir()
	copySlotRuntime(t, dir)
	Run(t, dir, "slot_t10-table-keyed-arrays.zig")
}

// TestSlot_Zig_T10TableKeyedArraysNegativeControl duplicates a key in a
// t.TempDir() copy of a lawful keyed array and requires the read to refuse.
func TestSlot_Zig_T10TableKeyedArraysNegativeControl(t *testing.T) {
	t.Parallel()

	if !zigAvailable() {
		t.Skip("zig toolchain not present")
	}
	dir := t.TempDir()
	copySlotRuntime(t, dir)
	if err := os.WriteFile(filepath.Join(dir, "keyed_negative.zig"), []byte(negativeHarness), 0o644); err != nil {
		t.Fatalf("write harness: %v", err)
	}
	Run(t, dir, "keyed_negative.zig")
}

// keyedTestUnit mirrors the corpus (tables/maps/Slots.schema's [Slot]int32 and
// Depth.schema's [Slot]Squad): one scalar-element keyed array and one
// table-element keyed array over the same two-variant key enum.
func keyedTestUnit() *ir.Unit {
	slot := &ir.Enum{Name: "Slot", Variants: []string{"Alpha", "Beta"}, Max: 2}
	squad := &ir.Struct{Name: "Squad", IsTable: true}

	seats := &ir.Field{
		Name:       "seats",
		Array:      ir.ArrayFixed,
		ArrayBound: 2,
		KeyEnum:    "Slot",
		KeyEnumRef: slot,
		Type:       ir.FieldType{Kind: ir.TInt, Signed: true, Width: 32},
	}
	keyed := &ir.Field{
		Name:       "keyed",
		Array:      ir.ArrayFixed,
		ArrayBound: 2,
		KeyEnum:    "Slot",
		KeyEnumRef: slot,
		Type:       ir.FieldType{Kind: ir.TNamed, Name: "Squad", Ref: squad},
	}
	return &ir.Unit{
		Package: "mapdemo",
		Files: []*ir.File{
			{Base: "Slots", Tables: []*ir.Struct{{Name: "Slots", IsTable: true, Fields: []*ir.Field{seats}}}},
			{Base: "Depth", Tables: []*ir.Struct{{Name: "Depth", IsTable: true, Fields: []*ir.Field{keyed}}}},
		},
		Tables: map[string]*ir.Struct{
			"Slots": {Name: "Slots", IsTable: true, Fields: []*ir.Field{seats}},
			"Depth": {Name: "Depth", IsTable: true, Fields: []*ir.Field{keyed}},
			"Squad": squad,
		},
		Enums: map[string]*ir.Enum{"Slot": slot},
	}
}

// negativeHarness duplicates a key in a temp copy and requires the read to
// refuse: it encodes a lawful two-slot keyed array, copies the bytes, rewrites
// the second key to repeat the first, and asserts decodeFrame refuses.
const negativeHarness = `const std = @import("std");
const keyed = @import("slot_t10-table-keyed-arrays.zig");

test "duplicate key in a temp copy refuses" {
    const value = [_]u8{ 0x0a, 0x00, 0x00, 0x00 };
    const present = [_]keyed.Present{
        .{ .key = 1, .value = value[0..] },
        .{ .key = 2, .value = value[0..] },
    };
    var good: [64]u8 = undefined;
    const n = try keyed.encodeFrame(&good, 4, 2, &present);

    // The temp copy: same bytes, then the second key (the single byte at
    // offset 10) is rewritten to repeat the first key.
    var copy: [64]u8 = undefined;
    @memcpy(copy[0..n], good[0..n]);
    try std.testing.expectEqual(@as(u8, 0x02), copy[10]);
    copy[10] = 0x01;

    var out: [2]keyed.Present = undefined;
    try std.testing.expectError(error.Refused, keyed.decodeFrame(copy[0..n], 4, 2, &out));
}
`

// zigAvailable reports whether the Zig toolchain is reachable, sourcing the SDK
// environment first exactly as Run does.
func zigAvailable() bool {
	if _, err := exec.LookPath("zig"); err == nil {
		return true
	}
	out, err := exec.Command("sh", "-c", `. "$HOME/sdk/env.sh" 2>/dev/null; command -v zig`).Output()
	return err == nil && len(strings.TrimSpace(string(out))) > 0
}

// copySlotRuntime copies the runtime slot (its only import is std) into dir so a
// harness can `@import` it there.
func copySlotRuntime(t *testing.T, dir string) {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("runtime", "slot_t10-table-keyed-arrays.zig"))
	if err != nil {
		t.Fatalf("read runtime slot: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "slot_t10-table-keyed-arrays.zig"), src, 0o644); err != nil {
		t.Fatalf("write runtime slot: %v", err)
	}
}
