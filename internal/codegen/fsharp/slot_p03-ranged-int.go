package fsharp

// Slot p03-ranged-int (packet): the ranged integer: value - min in bits_required(min, max) bits.
//
// The card that carries this slot replaces installP03RangedInt's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_p03-ranged-int.fs, its gate slot_p03-ranged-int-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installP03RangedInt(r *Registry) error {
	_ = r
	return errUnported("p03-ranged-int")
}
