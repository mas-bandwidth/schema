package fsharp

// Slot t05-table-blobs (table): the byte buffers *bytes and *string.
//
// The card that carries this slot replaces installT05TableBlobs's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t05-table-blobs.fs, its gate slot_t05-table-blobs-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT05TableBlobs(r *Registry) error {
	_ = r
	return errUnported("t05-table-blobs")
}
