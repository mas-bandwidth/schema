//go:build schema_leg_c2

// The t09-table-pointer-lists slot test (docs/briefs/SLOT-DIGESTS.md): list count rule first, then each reference. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T09TablePointerLists(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t09-table-pointer-lists")
}

func TestSlot_C2_T09TablePointerListsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t09-table-pointer-lists")
}
