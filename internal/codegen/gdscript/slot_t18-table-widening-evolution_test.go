//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_T18TableWideningEvolution is slot t18-table-widening-evolution's gate: the one widening rule: a narrower wire kind read into a wider field.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_T18TableWideningEvolution(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t18-table-widening-evolution")
	t.Fatal("unimplemented: t18-table-widening-evolution: the slot's proof is its card's")
}

// TestSlot_GDScript_T18TableWideningEvolutionNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_T18TableWideningEvolutionNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t18-table-widening-evolution")
	t.Fatal("unimplemented: t18-table-widening-evolution: the slot's negative control is its card's")
}
