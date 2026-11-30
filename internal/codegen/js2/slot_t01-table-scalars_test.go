//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_T01TableScalars is the t01-table-scalars slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_T01TableScalars(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t01-table-scalars")
}

// TestSlot_Js2_T01TableScalarsNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_T01TableScalarsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t01-table-scalars")
}
