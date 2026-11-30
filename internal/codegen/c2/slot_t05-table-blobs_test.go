//go:build schema_leg_c2

// The t05-table-blobs slot test (docs/briefs/SLOT-DIGESTS.md): the table blob encoding (not the packet BYTES primitive). Pre-wired: at
// base the slot is unimplemented, so both the oracle and its negative control
// fail with the slot's name.
package c2

import "testing"

func TestSlot_C2_T05TableBlobs(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t05-table-blobs")
}

func TestSlot_C2_T05TableBlobsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: c2-t05-table-blobs")
}
