//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_F06CardsTable is slot f06-cards-table's gate: the tables/cards corpus end to end.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_F06CardsTable(t *testing.T) {
	t.Parallel()
	requireSlot(t, "f06-cards-table")
	t.Fatal("unimplemented: f06-cards-table: the slot's proof is its card's")
}

// TestSlot_GDScript_F06CardsTableNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_F06CardsTableNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "f06-cards-table")
	t.Fatal("unimplemented: f06-cards-table: the slot's negative control is its card's")
}
