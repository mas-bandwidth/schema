//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_T19TableRetainUnknown is slot t19-table-retain-unknown's gate: LoadRetain / SaveRetain: unknown fields kept and re-saved.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_T19TableRetainUnknown(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t19-table-retain-unknown")
	t.Fatal("unimplemented: t19-table-retain-unknown: the slot's proof is its card's")
}

// TestSlot_GDScript_T19TableRetainUnknownNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_T19TableRetainUnknownNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t19-table-retain-unknown")
	t.Fatal("unimplemented: t19-table-retain-unknown: the slot's negative control is its card's")
}
