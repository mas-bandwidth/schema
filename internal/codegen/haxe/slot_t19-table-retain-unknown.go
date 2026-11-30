package haxe

// slotT19TableRetainUnknown is card haxe-t19-table-retain-unknown's Go hook (slots.go, docs/PORT-HAXE.md THE CARDS).
// It installs the slot's codecs on g (Gen: PacketField, PacketArray,
// PacketItems, TableStorageFor, TableFactsFor, Member, ModuleDecl, File).
// At the foundation it is a stub: the unit is refused by name.
func slotT19TableRetainUnknown(g *Gen) error {
	_ = g
	return errUnported("t19-table-retain-unknown")
}
