//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_T19TableRetainUnknown fails at base: the t19-table-retain-unknown slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_T19TableRetainUnknown(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t19-table-retain-unknown")
}

// TestSlot_Rust2_T19TableRetainUnknownNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_T19TableRetainUnknownNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t19-table-retain-unknown")
}
