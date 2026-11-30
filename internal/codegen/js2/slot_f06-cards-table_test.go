//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_F06CardsTable is the f06-cards-table slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_F06CardsTable(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-f06-cards-table")
}

// TestSlot_Js2_F06CardsTableNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_F06CardsTableNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-f06-cards-table")
}
