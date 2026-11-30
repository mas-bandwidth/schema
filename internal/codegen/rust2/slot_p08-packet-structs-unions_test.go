//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_P08PacketStructsUnions fails at base: the p08-packet-structs-unions slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_P08PacketStructsUnions(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-p08-packet-structs-unions")
}

// TestSlot_Rust2_P08PacketStructsUnionsNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_P08PacketStructsUnionsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-p08-packet-structs-unions")
}
