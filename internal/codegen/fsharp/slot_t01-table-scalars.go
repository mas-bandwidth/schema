package fsharp

// Slot t01-table-scalars (table): bool, the integers up to 64 bits, enums, flags and timestamps on the variable wire.
//
// The card that carries this slot replaces installT01TableScalars's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t01-table-scalars.fs, its gate slot_t01-table-scalars-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT01TableScalars(r *Registry) error {
	_ = r
	return errUnported("t01-table-scalars")
}
