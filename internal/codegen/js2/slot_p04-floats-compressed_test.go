//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_P04FloatsCompressed is the p04-floats-compressed slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_P04FloatsCompressed(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-p04-floats-compressed")
}

// TestSlot_Js2_P04FloatsCompressedNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_P04FloatsCompressedNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-p04-floats-compressed")
}
