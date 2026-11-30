//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_F01FixedFormCore fails at base: the f01-fixed-form-core slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_F01FixedFormCore(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-f01-fixed-form-core")
}

// TestSlot_Rust2_F01FixedFormCoreNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_F01FixedFormCoreNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-f01-fixed-form-core")
}
