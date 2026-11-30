//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_T08TableUnboundedLists is the t08-table-unbounded-lists slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_T08TableUnboundedLists(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t08-table-unbounded-lists")
}

// TestSlot_Js2_T08TableUnboundedListsNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_T08TableUnboundedListsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t08-table-unbounded-lists")
}
