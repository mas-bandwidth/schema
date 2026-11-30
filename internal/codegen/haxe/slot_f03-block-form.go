package haxe

// slotF03BlockForm is card haxe-f03-block-form's Go hook (slots.go, docs/PORT-HAXE.md THE CARDS).
// It installs the slot's codecs on g (Gen: PacketField, PacketArray,
// PacketItems, TableStorageFor, TableFactsFor, Member, ModuleDecl, File).
// At the foundation it is a stub: the unit is refused by name.
func slotF03BlockForm(g *Gen) error {
	_ = g
	return errUnported("f03-block-form")
}
