//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_F02FixedFormEvolution fails at base: the f02-fixed-form-evolution slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_F02FixedFormEvolution(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-f02-fixed-form-evolution")
}

// TestSlot_Rust2_F02FixedFormEvolutionNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_F02FixedFormEvolutionNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-f02-fixed-form-evolution")
}
