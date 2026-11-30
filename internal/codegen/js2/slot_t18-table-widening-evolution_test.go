//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_T18TableWideningEvolution is the t18-table-widening-evolution slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_T18TableWideningEvolution(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t18-table-widening-evolution")
}

// TestSlot_Js2_T18TableWideningEvolutionNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_T18TableWideningEvolutionNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t18-table-widening-evolution")
}
