package gdscript

// slotF06CardsTable is slot f06-cards-table's Carrier: the tables/cards corpus end to end
// (docs/PORT-GDSCRIPT.md, THE SLOTS; surface fixed).
//
// Pre-wired at the foundation: it answers errUnported until its card lands.
// The card replaces this function's body, and owns this file,
// runtime/slot_f06-cards-table.gd and slot_f06-cards-table_test.go.
func slotF06CardsTable() (*Carrier, error) {
	return nil, errUnported("f06-cards-table")
}
