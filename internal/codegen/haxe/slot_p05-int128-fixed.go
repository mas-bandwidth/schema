package haxe

// slotP05Int128Fixed is card haxe-p05-int128-fixed's Go hook (slots.go, docs/PORT-HAXE.md THE CARDS).
// It installs the slot's codecs on g (Gen: PacketField, PacketArray,
// PacketItems, TableStorageFor, TableFactsFor, Member, ModuleDecl, File).
// At the foundation it is a stub: the unit is refused by name.
func slotP05Int128Fixed(g *Gen) error {
	_ = g
	return errUnported("p05-int128-fixed")
}
