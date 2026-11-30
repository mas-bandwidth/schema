//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_P03RangedInt fails at base: the p03-ranged-int slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_P03RangedInt(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-p03-ranged-int")
}

// TestSlot_Rust2_P03RangedIntNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_P03RangedIntNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-p03-ranged-int")
}
