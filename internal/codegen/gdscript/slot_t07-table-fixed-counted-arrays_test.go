//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_T07TableFixedCountedArrays is slot t07-table-fixed-counted-arrays's gate: table [N]T and [..N]T arrays.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_T07TableFixedCountedArrays(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t07-table-fixed-counted-arrays")
	t.Fatal("unimplemented: t07-table-fixed-counted-arrays: the slot's proof is its card's")
}

// TestSlot_GDScript_T07TableFixedCountedArraysNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_T07TableFixedCountedArraysNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t07-table-fixed-counted-arrays")
	t.Fatal("unimplemented: t07-table-fixed-counted-arrays: the slot's negative control is its card's")
}
