//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_T15TablePacketTypes fails at base: the t15-table-packet-types slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_T15TablePacketTypes(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t15-table-packet-types")
}

// TestSlot_Rust2_T15TablePacketTypesNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_T15TablePacketTypesNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t15-table-packet-types")
}
