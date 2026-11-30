//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_T20TableMessageForm is slot t20-table-message-form's gate: form 2, the message form.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_T20TableMessageForm(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t20-table-message-form")
	t.Fatal("unimplemented: t20-table-message-form: the slot's proof is its card's")
}

// TestSlot_GDScript_T20TableMessageFormNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_T20TableMessageFormNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t20-table-message-form")
	t.Fatal("unimplemented: t20-table-message-form: the slot's negative control is its card's")
}
