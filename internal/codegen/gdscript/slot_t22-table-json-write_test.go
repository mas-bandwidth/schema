//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_T22TableJsonWrite is slot t22-table-json-write's gate: the text form, write (ToJson).
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_T22TableJsonWrite(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t22-table-json-write")
	t.Fatal("unimplemented: t22-table-json-write: the slot's proof is its card's")
}

// TestSlot_GDScript_T22TableJsonWriteNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_T22TableJsonWriteNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t22-table-json-write")
	t.Fatal("unimplemented: t22-table-json-write: the slot's negative control is its card's")
}
