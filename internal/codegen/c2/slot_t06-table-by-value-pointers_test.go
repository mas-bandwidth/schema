//go:build schema_leg_c2

// The t06-table-by-value-pointers slot test (docs/briefs/SLOT-DIGESTS.md): references name id-table slots, never invented offsets. Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T06TableByValuePointers(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t06-table-by-value-pointers")
}

func TestSlot_C2_T06TableByValuePointersNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t06-table-by-value-pointers")
}
