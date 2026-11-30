//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_P01ConstEnumFlags is slot p01-const-enum-flags's gate: packet constants, enums (None, variants from 1, Max) and flags sets.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_P01ConstEnumFlags(t *testing.T) {
	t.Parallel()
	requireSlot(t, "p01-const-enum-flags")
	t.Fatal("unimplemented: p01-const-enum-flags: the slot's proof is its card's")
}

// TestSlot_GDScript_P01ConstEnumFlagsNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_P01ConstEnumFlagsNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "p01-const-enum-flags")
	t.Fatal("unimplemented: p01-const-enum-flags: the slot's negative control is its card's")
}
