//go:build schema_leg_java2

package java2

import "testing"

// TestSlot_Java2_P06StringsBytes is the base claim for the p06-strings-bytes slot: unimplemented
// until the slot lands its generator, runtime and negative control.
func TestSlot_Java2_P06StringsBytes(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: java2-p06-strings-bytes")
}

// TestSlot_Java2_P06StringsBytesNegativeControl is the p06-strings-bytes slot's one named refusal:
// unimplemented until the slot lands the oracle it must make fail.
func TestSlot_Java2_P06StringsBytesNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: java2-p06-strings-bytes")
}
