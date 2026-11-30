//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_F04CookForm is the f04-cook-form slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_F04CookForm(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-f04-cook-form")
}

// TestSlot_Js2_F04CookFormNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_F04CookFormNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-f04-cook-form")
}
