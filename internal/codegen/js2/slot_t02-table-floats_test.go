//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_T02TableFloats is the t02-table-floats slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_T02TableFloats(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t02-table-floats")
}

// TestSlot_Js2_T02TableFloatsNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_T02TableFloatsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t02-table-floats")
}
