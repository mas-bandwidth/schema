//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_T06TableByValuePointers is slot t06-table-by-value-pointers's gate: table fields holding a table by value, and *T pointers over the flat node table.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_T06TableByValuePointers(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t06-table-by-value-pointers")
	t.Fatal("unimplemented: t06-table-by-value-pointers: the slot's proof is its card's")
}

// TestSlot_GDScript_T06TableByValuePointersNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_T06TableByValuePointersNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t06-table-by-value-pointers")
	t.Fatal("unimplemented: t06-table-by-value-pointers: the slot's negative control is its card's")
}
