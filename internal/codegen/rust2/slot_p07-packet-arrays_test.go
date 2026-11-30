//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_P07PacketArrays fails at base: the p07-packet-arrays slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_P07PacketArrays(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-p07-packet-arrays")
}

// TestSlot_Rust2_P07PacketArraysNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_P07PacketArraysNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-p07-packet-arrays")
}
