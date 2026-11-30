//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_T12TableOptionals is slot t12-table-optionals's gate: table ?T optionals.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_T12TableOptionals(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t12-table-optionals")
	t.Fatal("unimplemented: t12-table-optionals: the slot's proof is its card's")
}

// TestSlot_GDScript_T12TableOptionalsNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_T12TableOptionalsNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t12-table-optionals")
	t.Fatal("unimplemented: t12-table-optionals: the slot's negative control is its card's")
}
