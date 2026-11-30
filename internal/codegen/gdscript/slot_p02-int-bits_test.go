//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_P02IntBits is slot p02-int-bits's gate: packet signed bare intN, bits(N) and timestamp fields.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_P02IntBits(t *testing.T) {
	t.Parallel()
	requireSlot(t, "p02-int-bits")
	t.Fatal("unimplemented: p02-int-bits: the slot's proof is its card's")
}

// TestSlot_GDScript_P02IntBitsNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_P02IntBitsNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "p02-int-bits")
	t.Fatal("unimplemented: p02-int-bits: the slot's negative control is its card's")
}
