//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_T17TableDefaultsRenames is the t17-table-defaults-renames slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_T17TableDefaultsRenames(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t17-table-defaults-renames")
}

// TestSlot_Js2_T17TableDefaultsRenamesNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_T17TableDefaultsRenamesNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t17-table-defaults-renames")
}
