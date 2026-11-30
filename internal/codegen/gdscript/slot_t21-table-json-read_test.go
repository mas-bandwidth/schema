//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_T21TableJsonRead is slot t21-table-json-read's gate: the text form, read (FromJson).
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_T21TableJsonRead(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t21-table-json-read")
	t.Fatal("unimplemented: t21-table-json-read: the slot's proof is its card's")
}

// TestSlot_GDScript_T21TableJsonReadNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_T21TableJsonReadNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t21-table-json-read")
	t.Fatal("unimplemented: t21-table-json-read: the slot's negative control is its card's")
}
