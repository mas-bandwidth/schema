//go:build schema_leg_c2

// The f02-fixed-form-evolution slot test (docs/briefs/SLOT-DIGESTS.md): reads layouts recorded in the lineage lock, retired ones included. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_F02FixedFormEvolution(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-f02-fixed-form-evolution")
}

func TestSlot_C2_F02FixedFormEvolutionNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-f02-fixed-form-evolution")
}
