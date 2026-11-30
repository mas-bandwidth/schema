//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_T06TableByValuePointers fails at base: the t06-table-by-value-pointers slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_T06TableByValuePointers(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t06-table-by-value-pointers")
}

// TestSlot_Rust2_T06TableByValuePointersNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_T06TableByValuePointersNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t06-table-by-value-pointers")
}
