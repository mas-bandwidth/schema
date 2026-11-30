//go:build schema_leg_c2

// The f03-block-form slot test (docs/briefs/SLOT-DIGESTS.md): rows in blocks; pitch/count checks before any row read. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_F03BlockForm(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-f03-block-form")
}

func TestSlot_C2_F03BlockFormNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-f03-block-form")
}
