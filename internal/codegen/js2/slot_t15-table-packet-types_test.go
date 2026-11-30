//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_T15TablePacketTypes is the t15-table-packet-types slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_T15TablePacketTypes(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t15-table-packet-types")
}

// TestSlot_Js2_T15TablePacketTypesNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_T15TablePacketTypesNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t15-table-packet-types")
}
