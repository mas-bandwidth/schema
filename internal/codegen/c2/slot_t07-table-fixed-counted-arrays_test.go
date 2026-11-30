//go:build schema_leg_c2

// The t07-table-fixed-counted-arrays slot test (docs/briefs/SLOT-DIGESTS.md): fixed arrays carry no count; counted bounded before iteration. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T07TableFixedCountedArrays(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t07-table-fixed-counted-arrays")
}

func TestSlot_C2_T07TableFixedCountedArraysNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t07-table-fixed-counted-arrays")
}
