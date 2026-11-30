//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_T14TableUnionsAnyArm is the t14-table-unions-any-arm slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_T14TableUnionsAnyArm(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t14-table-unions-any-arm")
}

// TestSlot_Js2_T14TableUnionsAnyArmNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_T14TableUnionsAnyArmNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t14-table-unions-any-arm")
}
