//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_F01FixedFormCore is the f01-fixed-form-core slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_F01FixedFormCore(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-f01-fixed-form-core")
}

// TestSlot_Js2_F01FixedFormCoreNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_F01FixedFormCoreNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-f01-fixed-form-core")
}
