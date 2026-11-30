//go:build schema_leg_java2

package java2

import "testing"

// TestSlot_Java2_P02IntBits is the base claim for the p02-int-bits slot: unimplemented
// until the slot lands its generator, runtime and negative control.
func TestSlot_Java2_P02IntBits(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: java2-p02-int-bits")
}

// TestSlot_Java2_P02IntBitsNegativeControl is the p02-int-bits slot's one named refusal:
// unimplemented until the slot lands the oracle it must make fail.
func TestSlot_Java2_P02IntBitsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: java2-p02-int-bits")
}
