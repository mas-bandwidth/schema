//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_P08PacketStructsUnions is the p08-packet-structs-unions slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_P08PacketStructsUnions(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-p08-packet-structs-unions")
}

// TestSlot_Js2_P08PacketStructsUnionsNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_P08PacketStructsUnionsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-p08-packet-structs-unions")
}
