//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_T22TableJsonWrite is the t22-table-json-write slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_T22TableJsonWrite(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t22-table-json-write")
}

// TestSlot_Js2_T22TableJsonWriteNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_T22TableJsonWriteNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t22-table-json-write")
}
