//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_F01FixedFormCore is slot f01-fixed-form-core's gate: form 3, the fixed form: load, measure and save.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_F01FixedFormCore(t *testing.T) {
	t.Parallel()
	requireSlot(t, "f01-fixed-form-core")
	t.Fatal("unimplemented: f01-fixed-form-core: the slot's proof is its card's")
}

// TestSlot_GDScript_F01FixedFormCoreNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_F01FixedFormCoreNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "f01-fixed-form-core")
	t.Fatal("unimplemented: f01-fixed-form-core: the slot's negative control is its card's")
}
