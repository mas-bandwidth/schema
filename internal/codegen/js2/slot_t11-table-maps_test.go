//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_T11TableMaps is the t11-table-maps slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_T11TableMaps(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t11-table-maps")
}

// TestSlot_Js2_T11TableMapsNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_T11TableMapsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t11-table-maps")
}
