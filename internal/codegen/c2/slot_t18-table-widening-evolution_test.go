//go:build schema_leg_c2

// The t18-table-widening-evolution slot test (docs/briefs/SLOT-DIGESTS.md): widening accepts older layouts and reports the class honestly. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T18TableWideningEvolution(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t18-table-widening-evolution")
}

func TestSlot_C2_T18TableWideningEvolutionNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t18-table-widening-evolution")
}
