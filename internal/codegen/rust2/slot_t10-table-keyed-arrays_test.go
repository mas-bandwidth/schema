//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_T10TableKeyedArrays fails at base: the t10-table-keyed-arrays slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_T10TableKeyedArrays(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t10-table-keyed-arrays")
}

// TestSlot_Rust2_T10TableKeyedArraysNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_T10TableKeyedArraysNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t10-table-keyed-arrays")
}
