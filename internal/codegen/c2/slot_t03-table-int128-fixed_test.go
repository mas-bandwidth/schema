//go:build schema_leg_c2

// The t03-table-int128-fixed slot test (docs/briefs/SLOT-DIGESTS.md): 128-bit and scaled encodings, never clamp. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T03TableInt128Fixed(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t03-table-int128-fixed")
}

func TestSlot_C2_T03TableInt128FixedNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t03-table-int128-fixed")
}
