package gdscript

// slotT05TableBlobs is slot t05-table-blobs's Carrier: table *bytes and *string blobs
// (docs/PORT-GDSCRIPT.md, THE SLOTS; surface table).
//
// Pre-wired at the foundation: it answers errUnported until its card lands.
// The card replaces this function's body, and owns this file,
// runtime/slot_t05-table-blobs.gd and slot_t05-table-blobs_test.go.
func slotT05TableBlobs() (*Carrier, error) {
	return nil, errUnported("t05-table-blobs")
}
