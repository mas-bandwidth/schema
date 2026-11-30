package haxe

// slotT20TableMessageForm is card haxe-t20-table-message-form's Go hook (slots.go, docs/PORT-HAXE.md THE CARDS).
// It installs the slot's codecs on g (Gen: PacketField, PacketArray,
// PacketItems, TableStorageFor, TableFactsFor, Member, ModuleDecl, File).
// At the foundation it is a stub: the unit is refused by name.
func slotT20TableMessageForm(g *Gen) error {
	_ = g
	return errUnported("t20-table-message-form")
}
