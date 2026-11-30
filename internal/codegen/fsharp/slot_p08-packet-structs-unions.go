package fsharp

// Slot p08-packet-structs-unions (packet): a nested type, a union, an if branch and align.
//
// The card that carries this slot replaces installP08PacketStructsUnions's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_p08-packet-structs-unions.fs, its gate slot_p08-packet-structs-unions-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installP08PacketStructsUnions(r *Registry) error {
	_ = r
	return errUnported("p08-packet-structs-unions")
}
