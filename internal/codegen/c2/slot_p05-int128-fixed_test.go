//go:build schema_leg_c2

// The p05-int128-fixed slot test (docs/briefs/SLOT-DIGESTS.md): uint128, ranged int128, fixed(I,F)/ufixed(I,F). Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_P05Int128Fixed(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-p05-int128-fixed")
}

func TestSlot_C2_P05Int128FixedNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-p05-int128-fixed")
}
