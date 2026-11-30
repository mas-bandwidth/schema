//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_F04CookForm is slot f04-cook-form's gate: the cooked form accelerator (SCHMCOOK).
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_F04CookForm(t *testing.T) {
	t.Parallel()
	requireSlot(t, "f04-cook-form")
	t.Fatal("unimplemented: f04-cook-form: the slot's proof is its card's")
}

// TestSlot_GDScript_F04CookFormNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_F04CookFormNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "f04-cook-form")
	t.Fatal("unimplemented: f04-cook-form: the slot's negative control is its card's")
}
