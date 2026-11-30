//go:build schema_leg_c2

// The t01-table-scalars slot test (docs/briefs/SLOT-DIGESTS.md): per-field references on the table wire; the 4 verdict. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T01TableScalars(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t01-table-scalars")
}

func TestSlot_C2_T01TableScalarsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t01-table-scalars")
}
