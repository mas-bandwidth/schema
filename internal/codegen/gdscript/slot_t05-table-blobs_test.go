//go:build schema_leg_gdscript

package gdscript

import "testing"

// TestSlot_GDScript_T05TableBlobs is slot t05-table-blobs's gate: table *bytes and *string blobs.
// At the foundation it fails, because the slot answers errUnported; its card
// replaces this body with the proof the card names (docs/PORT-GDSCRIPT.md,
// THE SLOTS).
func TestSlot_GDScript_T05TableBlobs(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t05-table-blobs")
	t.Fatal("unimplemented: t05-table-blobs: the slot's proof is its card's")
}

// TestSlot_GDScript_T05TableBlobsNegativeControl is the slot's negative control: the
// card plants one mutation in a copy of its emitted code or runtime and
// requires its gate red. At the foundation it fails like the gate.
func TestSlot_GDScript_T05TableBlobsNegativeControl(t *testing.T) {
	t.Parallel()
	requireSlot(t, "t05-table-blobs")
	t.Fatal("unimplemented: t05-table-blobs: the slot's negative control is its card's")
}
