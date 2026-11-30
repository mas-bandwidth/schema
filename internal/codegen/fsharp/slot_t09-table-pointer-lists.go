package fsharp

// Slot t09-table-pointer-lists (table): lists of pointers []*T.
//
// The card that carries this slot replaces installT09TablePointerLists's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t09-table-pointer-lists.fs, its gate slot_t09-table-pointer-lists-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT09TablePointerLists(r *Registry) error {
	_ = r
	return errUnported("t09-table-pointer-lists")
}
