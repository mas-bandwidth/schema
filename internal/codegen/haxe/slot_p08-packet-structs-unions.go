package haxe

// slotP08PacketStructsUnions is card haxe-p08-packet-structs-unions's Go hook (slots.go, docs/PORT-HAXE.md THE CARDS).
// It installs the slot's codecs on g (Gen: PacketField, PacketArray,
// PacketItems, TableStorageFor, TableFactsFor, Member, ModuleDecl, File).
// At the foundation it is a stub: the unit is refused by name.
func slotP08PacketStructsUnions(g *Gen) error {
	_ = g
	return errUnported("p08-packet-structs-unions")
}
