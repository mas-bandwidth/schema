//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_T04TableStringsBytes is the t04-table-strings-bytes slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_T04TableStringsBytes(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t04-table-strings-bytes")
}

// TestSlot_Js2_T04TableStringsBytesNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_T04TableStringsBytesNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t04-table-strings-bytes")
}
