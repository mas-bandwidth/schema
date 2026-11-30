//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_T14TableUnionsAnyArm fails at base: the t14-table-unions-any-arm slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_T14TableUnionsAnyArm(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t14-table-unions-any-arm")
}

// TestSlot_Rust2_T14TableUnionsAnyArmNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_T14TableUnionsAnyArmNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t14-table-unions-any-arm")
}
