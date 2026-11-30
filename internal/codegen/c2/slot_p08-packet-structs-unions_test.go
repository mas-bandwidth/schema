//go:build schema_leg_c2

// The p08-packet-structs-unions slot test (docs/briefs/SLOT-DIGESTS.md): nested types, if/else, unions by tag; untaken side zeroed. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_P08PacketStructsUnions(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-p08-packet-structs-unions")
}

func TestSlot_C2_P08PacketStructsUnionsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-p08-packet-structs-unions")
}
