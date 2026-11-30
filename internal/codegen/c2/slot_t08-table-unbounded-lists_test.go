//go:build schema_leg_c2

// The t08-table-unbounded-lists slot test (docs/briefs/SLOT-DIGESTS.md): count-then-elements; hostile counts refuse without allocating. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T08TableUnboundedLists(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t08-table-unbounded-lists")
}

func TestSlot_C2_T08TableUnboundedListsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t08-table-unbounded-lists")
}
