package fsharp

// Slot t08-table-unbounded-lists (table): unbounded []T lists and text lists.
//
// The card that carries this slot replaces installT08TableUnboundedLists's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t08-table-unbounded-lists.fs, its gate slot_t08-table-unbounded-lists-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT08TableUnboundedLists(r *Registry) error {
	_ = r
	return errUnported("t08-table-unbounded-lists")
}
