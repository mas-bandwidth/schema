//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_T20TableMessageForm is the t20-table-message-form slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_T20TableMessageForm(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t20-table-message-form")
}

// TestSlot_Js2_T20TableMessageFormNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_T20TableMessageFormNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t20-table-message-form")
}
