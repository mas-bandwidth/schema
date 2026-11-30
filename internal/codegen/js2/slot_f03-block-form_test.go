//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_F03BlockForm is the f03-block-form slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_F03BlockForm(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-f03-block-form")
}

// TestSlot_Js2_F03BlockFormNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_F03BlockFormNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-f03-block-form")
}
