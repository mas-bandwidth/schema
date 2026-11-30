//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_T07TableFixedCountedArrays is the t07-table-fixed-counted-arrays slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_T07TableFixedCountedArrays(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t07-table-fixed-counted-arrays")
}

// TestSlot_Js2_T07TableFixedCountedArraysNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_T07TableFixedCountedArraysNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t07-table-fixed-counted-arrays")
}
