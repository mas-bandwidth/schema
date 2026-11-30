package fsharp

// Slot t14-table-unions-any-arm (table): a union whose arms are any field line.
//
// The card that carries this slot replaces installT14TableUnionsAnyArm's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t14-table-unions-any-arm.fs, its gate slot_t14-table-unions-any-arm-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT14TableUnionsAnyArm(r *Registry) error {
	_ = r
	return errUnported("t14-table-unions-any-arm")
}
