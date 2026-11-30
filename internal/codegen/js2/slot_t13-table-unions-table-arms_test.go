//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_T13TableUnionsTableArms is the t13-table-unions-table-arms slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_T13TableUnionsTableArms(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t13-table-unions-table-arms")
}

// TestSlot_Js2_T13TableUnionsTableArmsNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_T13TableUnionsTableArmsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t13-table-unions-table-arms")
}
