package haxe

// slotP04FloatsCompressed is card haxe-p04-floats-compressed's Go hook (slots.go, docs/PORT-HAXE.md THE CARDS).
// It installs the slot's codecs on g (Gen: PacketField, PacketArray,
// PacketItems, TableStorageFor, TableFactsFor, Member, ModuleDecl, File).
// At the foundation it is a stub: the unit is refused by name.
func slotP04FloatsCompressed(g *Gen) error {
	_ = g
	return errUnported("p04-floats-compressed")
}
