//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_T08TableUnboundedLists is slot t08-table-unbounded-lists's gate: table []T lists and unbounded string.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_T08TableUnboundedLists(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t08-table-unbounded-lists")
	t.Fatal("unimplemented: t08-table-unbounded-lists: the slot's proof is its card's")
}

// TestSlot_GDScript_T08TableUnboundedListsNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_T08TableUnboundedListsNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t08-table-unbounded-lists")
	t.Fatal("unimplemented: t08-table-unbounded-lists: the slot's negative control is its card's")
}
