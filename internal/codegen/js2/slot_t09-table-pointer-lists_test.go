//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_T09TablePointerLists is the t09-table-pointer-lists slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_T09TablePointerLists(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t09-table-pointer-lists")
}

// TestSlot_Js2_T09TablePointerListsNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_T09TablePointerListsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t09-table-pointer-lists")
}
