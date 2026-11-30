//go:build schema_leg_c2

// The p01-const-enum-flags slot test (docs/briefs/SLOT-DIGESTS.md): const, reserved, enum ordinal, flags raw bits. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_P01ConstEnumFlags(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-p01-const-enum-flags")
}

func TestSlot_C2_P01ConstEnumFlagsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-p01-const-enum-flags")
}
