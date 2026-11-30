//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_P02IntBits fails at base: the p02-int-bits slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_P02IntBits(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-p02-int-bits")
}

// TestSlot_Rust2_P02IntBitsNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_P02IntBitsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-p02-int-bits")
}
