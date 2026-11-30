package haxe

// slotF06CardsTable is card haxe-f06-cards-table's Go hook (slots.go, docs/PORT-HAXE.md THE CARDS).
// It installs the slot's codecs on g (Gen: PacketField, PacketArray,
// PacketItems, TableStorageFor, TableFactsFor, Member, ModuleDecl, File).
// At the foundation it is a stub: the unit is refused by name.
func slotF06CardsTable(g *Gen) error {
	_ = g
	return errUnported("f06-cards-table")
}
