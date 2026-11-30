//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_P07PacketArrays is the p07-packet-arrays slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_P07PacketArrays(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-p07-packet-arrays")
}

// TestSlot_Js2_P07PacketArraysNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_P07PacketArraysNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-p07-packet-arrays")
}
