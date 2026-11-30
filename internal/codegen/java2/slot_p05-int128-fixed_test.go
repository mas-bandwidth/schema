//go:build schema_leg_java2

package java2

import "testing"

// TestSlot_Java2_P05Int128Fixed is the base claim for the p05-int128-fixed slot: unimplemented
// until the slot lands its generator, runtime and negative control.
func TestSlot_Java2_P05Int128Fixed(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: java2-p05-int128-fixed")
}

// TestSlot_Java2_P05Int128FixedNegativeControl is the p05-int128-fixed slot's one named refusal:
// unimplemented until the slot lands the oracle it must make fail.
func TestSlot_Java2_P05Int128FixedNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: java2-p05-int128-fixed")
}
