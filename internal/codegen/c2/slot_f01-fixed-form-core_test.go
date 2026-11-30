//go:build schema_leg_c2

// The f01-fixed-form-core slot test (docs/briefs/SLOT-DIGESTS.md): fixed layout at settled offsets; layout identity from the lock, never the wire. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_F01FixedFormCore(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-f01-fixed-form-core")
}

func TestSlot_C2_F01FixedFormCoreNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-f01-fixed-form-core")
}
