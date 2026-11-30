package fsharp

// Slot f06-cards-table (fixed): the card record (tables/cards, docs/CARDS.md).
//
// The card that carries this slot replaces installF06CardsTable's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_f06-cards-table.fs, its gate slot_f06-cards-table-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installF06CardsTable(r *Registry) error {
	_ = r
	return errUnported("f06-cards-table")
}
