//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_T07TableFixedCountedArrays fails at base: the t07-table-fixed-counted-arrays slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_T07TableFixedCountedArrays(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t07-table-fixed-counted-arrays")
}

// TestSlot_Rust2_T07TableFixedCountedArraysNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_T07TableFixedCountedArraysNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t07-table-fixed-counted-arrays")
}
