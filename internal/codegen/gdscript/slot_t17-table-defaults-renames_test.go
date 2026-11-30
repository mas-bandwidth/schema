//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_T17TableDefaultsRenames is slot t17-table-defaults-renames's gate: table declared defaults, `| required` and `was` renames.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_T17TableDefaultsRenames(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t17-table-defaults-renames")
	t.Fatal("unimplemented: t17-table-defaults-renames: the slot's proof is its card's")
}

// TestSlot_GDScript_T17TableDefaultsRenamesNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_T17TableDefaultsRenamesNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t17-table-defaults-renames")
	t.Fatal("unimplemented: t17-table-defaults-renames: the slot's negative control is its card's")
}
