//go:build schema_leg_c2

// The p02-int-bits slot test (docs/briefs/SLOT-DIGESTS.md): bits(N), bare intN/uintN, bool; low-32-first past 32. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_P02IntBits(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-p02-int-bits")
}

func TestSlot_C2_P02IntBitsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-p02-int-bits")
}
