//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_T04TableStringsBytes is slot t04-table-strings-bytes's gate: table string(N) and bytes(N) fields.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_T04TableStringsBytes(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t04-table-strings-bytes")
	t.Fatal("unimplemented: t04-table-strings-bytes: the slot's proof is its card's")
}

// TestSlot_GDScript_T04TableStringsBytesNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_T04TableStringsBytesNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t04-table-strings-bytes")
	t.Fatal("unimplemented: t04-table-strings-bytes: the slot's negative control is its card's")
}
