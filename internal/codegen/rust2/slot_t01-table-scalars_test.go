//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_T01TableScalars fails at base: the t01-table-scalars slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_T01TableScalars(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t01-table-scalars")
}

// TestSlot_Rust2_T01TableScalarsNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_T01TableScalarsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t01-table-scalars")
}
