//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_P05Int128Fixed is the p05-int128-fixed slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_P05Int128Fixed(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-p05-int128-fixed")
}

// TestSlot_Js2_P05Int128FixedNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_P05Int128FixedNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-p05-int128-fixed")
}
