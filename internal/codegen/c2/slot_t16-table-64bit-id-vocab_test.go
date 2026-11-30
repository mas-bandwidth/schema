//go:build schema_leg_c2

// The t16-table-64bit-id-vocab slot test (docs/briefs/SLOT-DIGESTS.md): full 64-bit ids resolved only via the id table. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T16Table64bitIdVocab(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t16-table-64bit-id-vocab")
}

func TestSlot_C2_T16Table64bitIdVocabNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t16-table-64bit-id-vocab")
}
