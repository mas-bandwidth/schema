//go:build schema_leg_c2

// The t11-table-maps slot test (docs/briefs/SLOT-DIGESTS.md): count then key/value; repeated keys are damage. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T11TableMaps(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t11-table-maps")
}

func TestSlot_C2_T11TableMapsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t11-table-maps")
}
