package fsharp

// Slot p02-int-bits (packet): bits(N), bool, the unranged integers and reserved(N).
//
// The card that carries this slot replaces installP02IntBits's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_p02-int-bits.fs, its gate slot_p02-int-bits-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installP02IntBits(r *Registry) error {
	_ = r
	return errUnported("p02-int-bits")
}
