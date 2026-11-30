package fsharp

// Slot p01-const-enum-flags (packet): const declarations, enums and flags: the enum and flags types, a const item on the wire.
//
// The card that carries this slot replaces installP01ConstEnumFlags's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_p01-const-enum-flags.fs, its gate slot_p01-const-enum-flags-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installP01ConstEnumFlags(r *Registry) error {
	_ = r
	return errUnported("p01-const-enum-flags")
}
