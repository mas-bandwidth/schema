//go:build schema_leg_js2

package js2

import "testing"

// TestSlot_Js2_T05TableBlobs is the t05-table-blobs slot's base marker: the emitter is not
// implemented yet, so it fails loudly rather than claiming a codec it never
// wrote.
func TestSlot_Js2_T05TableBlobs(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t05-table-blobs")
}

// TestSlot_Js2_T05TableBlobsNegativeControl is the same marker under the negative
// control, so the slot's absence is observable from both directions.
func TestSlot_Js2_T05TableBlobsNegativeControl(t *testing.T) {
	t.Parallel()
	t.Fatalf("unimplemented: js2-t05-table-blobs")
}
