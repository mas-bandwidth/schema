//go:build schema_leg_c2

// The p03-ranged-int slot test (docs/briefs/SLOT-DIGESTS.md): PUT_RANGED/GET_RANGED, unsigned offset, never clamp. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_P03RangedInt(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-p03-ranged-int")
}

func TestSlot_C2_P03RangedIntNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-p03-ranged-int")
}
