//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_T18TableWideningEvolution fails at base: the t18-table-widening-evolution slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_T18TableWideningEvolution(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t18-table-widening-evolution")
}

// TestSlot_Rust2_T18TableWideningEvolutionNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_T18TableWideningEvolutionNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t18-table-widening-evolution")
}
