//go:build schema_leg_rust2

package rust2

import "testing"

// TestSlot_Rust2_T08TableUnboundedLists fails at base: the t08-table-unbounded-lists slot is pre-wired but
// unimplemented.
func TestSlot_Rust2_T08TableUnboundedLists(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t08-table-unbounded-lists")
}

// TestSlot_Rust2_T08TableUnboundedListsNegativeControl fails at base alongside the positive test:
// the slot's negative control is not written yet.
func TestSlot_Rust2_T08TableUnboundedListsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: rust2-t08-table-unbounded-lists")
}
