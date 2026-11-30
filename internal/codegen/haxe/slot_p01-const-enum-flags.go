package haxe

// slotP01ConstEnumFlags is card haxe-p01-const-enum-flags's Go hook (slots.go, docs/PORT-HAXE.md THE CARDS).
// It installs the slot's codecs on g (Gen: PacketField, PacketArray,
// PacketItems, TableStorageFor, TableFactsFor, Member, ModuleDecl, File).
// At the foundation it is a stub: the unit is refused by name.
func slotP01ConstEnumFlags(g *Gen) error {
	_ = g
	return errUnported("p01-const-enum-flags")
}
