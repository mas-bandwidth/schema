//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_T06TableByValuePointers is the t06-table-by-value-pointers slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_T06TableByValuePointers(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t06-table-by-value-pointers")
}

// TestSlot_Js2_T06TableByValuePointersNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_T06TableByValuePointersNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t06-table-by-value-pointers")
}
