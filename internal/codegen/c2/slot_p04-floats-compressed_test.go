//go:build schema_leg_c2

// The p04-floats-compressed slot test (docs/briefs/SLOT-DIGESTS.md): IEEE-754 finite floats; the two-rounding compressed path. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_P04FloatsCompressed(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-p04-floats-compressed")
}

func TestSlot_C2_P04FloatsCompressedNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-p04-floats-compressed")
}
