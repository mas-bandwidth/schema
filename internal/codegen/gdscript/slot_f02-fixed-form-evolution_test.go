//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_F02FixedFormEvolution is slot f02-fixed-form-evolution's gate: form 3 across the lineage: a newer reader reads older layouts.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_F02FixedFormEvolution(t *testing.T) {
	t.Parallel()
	requireSlot(t, "f02-fixed-form-evolution")
	t.Fatal("unimplemented: f02-fixed-form-evolution: the slot's proof is its card's")
}

// TestSlot_GDScript_F02FixedFormEvolutionNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_F02FixedFormEvolutionNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "f02-fixed-form-evolution")
	t.Fatal("unimplemented: f02-fixed-form-evolution: the slot's negative control is its card's")
}
