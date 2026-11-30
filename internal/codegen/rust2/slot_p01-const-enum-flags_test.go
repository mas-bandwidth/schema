//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_P01ConstEnumFlags fails at base: the p01-const-enum-flags slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_P01ConstEnumFlags(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-p01-const-enum-flags")
}

// TestSlot_Rust2_P01ConstEnumFlagsNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_P01ConstEnumFlagsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-p01-const-enum-flags")
}
