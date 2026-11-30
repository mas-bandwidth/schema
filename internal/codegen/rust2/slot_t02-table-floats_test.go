//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_T02TableFloats fails at base: the t02-table-floats slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_T02TableFloats(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t02-table-floats")
}

// TestSlot_Rust2_T02TableFloatsNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_T02TableFloatsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t02-table-floats")
}
