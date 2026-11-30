//go:build schema_leg_c2

// The p07-packet-arrays slot test (docs/briefs/SLOT-DIGESTS.md): [N]T, [Min..N]T/[..N]T; count bounded before iteration. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_P07PacketArrays(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-p07-packet-arrays")
}

func TestSlot_C2_P07PacketArraysNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-p07-packet-arrays")
}
