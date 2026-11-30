//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_T12TableOptionals is the t12-table-optionals slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_T12TableOptionals(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t12-table-optionals")
}

// TestSlot_Js2_T12TableOptionalsNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_T12TableOptionalsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t12-table-optionals")
}
