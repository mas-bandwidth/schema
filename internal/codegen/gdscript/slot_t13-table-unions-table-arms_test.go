//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_T13TableUnionsTableArms is slot t13-table-unions-table-arms's gate: table unions with table arms.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_T13TableUnionsTableArms(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t13-table-unions-table-arms")
	t.Fatal("unimplemented: t13-table-unions-table-arms: the slot's proof is its card's")
}

// TestSlot_GDScript_T13TableUnionsTableArmsNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_T13TableUnionsTableArmsNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t13-table-unions-table-arms")
	t.Fatal("unimplemented: t13-table-unions-table-arms: the slot's negative control is its card's")
}
