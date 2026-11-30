//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_P03RangedInt is the p03-ranged-int slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_P03RangedInt(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-p03-ranged-int")
}

// TestSlot_Js2_P03RangedIntNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_P03RangedIntNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-p03-ranged-int")
}
