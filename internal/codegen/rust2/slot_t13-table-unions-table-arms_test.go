//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_T13TableUnionsTableArms fails at base: the t13-table-unions-table-arms slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_T13TableUnionsTableArms(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t13-table-unions-table-arms")
}

// TestSlot_Rust2_T13TableUnionsTableArmsNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_T13TableUnionsTableArmsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t13-table-unions-table-arms")
}
