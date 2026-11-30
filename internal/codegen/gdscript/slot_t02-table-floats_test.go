//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_T02TableFloats is slot t02-table-floats's gate: table float32, float64 and compressed float fields.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_T02TableFloats(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t02-table-floats")
	t.Fatal("unimplemented: t02-table-floats: the slot's proof is its card's")
}

// TestSlot_GDScript_T02TableFloatsNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_T02TableFloatsNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t02-table-floats")
	t.Fatal("unimplemented: t02-table-floats: the slot's negative control is its card's")
}
