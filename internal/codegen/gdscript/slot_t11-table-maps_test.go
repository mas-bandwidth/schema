//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_T11TableMaps is slot t11-table-maps's gate: table map[K]V.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_T11TableMaps(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t11-table-maps")
	t.Fatal("unimplemented: t11-table-maps: the slot's proof is its card's")
}

// TestSlot_GDScript_T11TableMapsNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_T11TableMapsNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t11-table-maps")
	t.Fatal("unimplemented: t11-table-maps: the slot's negative control is its card's")
}
