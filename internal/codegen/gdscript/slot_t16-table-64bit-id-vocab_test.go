//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_T16Table64bitIdVocab is slot t16-table-64bit-id-vocab's gate: the id table's strict rules (first-use order, distinct, unused, cap) and the integrity trailer.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_T16Table64bitIdVocab(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t16-table-64bit-id-vocab")
	t.Fatal("unimplemented: t16-table-64bit-id-vocab: the slot's proof is its card's")
}

// TestSlot_GDScript_T16Table64bitIdVocabNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_T16Table64bitIdVocabNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t16-table-64bit-id-vocab")
	t.Fatal("unimplemented: t16-table-64bit-id-vocab: the slot's negative control is its card's")
}
