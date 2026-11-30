//go:build schema_leg_c2

// The t10-table-keyed-arrays slot test (docs/briefs/SLOT-DIGESTS.md): key+element pairs in declared order. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T10TableKeyedArrays(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t10-table-keyed-arrays")
}

func TestSlot_C2_T10TableKeyedArraysNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t10-table-keyed-arrays")
}
