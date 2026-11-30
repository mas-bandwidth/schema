package fsharp

// Slot t06-table-by-value-pointers (table): a nested table by value (kind 13) and a pointer (kind 17, the node table).
//
// The card that carries this slot replaces installT06TableByValuePointers's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t06-table-by-value-pointers.fs, its gate slot_t06-table-by-value-pointers-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT06TableByValuePointers(r *Registry) error {
	_ = r
	return errUnported("t06-table-by-value-pointers")
}
