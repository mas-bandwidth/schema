//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_T10TableKeyedArrays is the t10-table-keyed-arrays slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_T10TableKeyedArrays(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t10-table-keyed-arrays")
}

// TestSlot_Js2_T10TableKeyedArraysNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_T10TableKeyedArraysNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t10-table-keyed-arrays")
}
