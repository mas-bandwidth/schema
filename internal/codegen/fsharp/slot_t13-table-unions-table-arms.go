package fsharp

// Slot t13-table-unions-table-arms (table): a union with table arms (kind 15).
//
// The card that carries this slot replaces installT13TableUnionsTableArms's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t13-table-unions-table-arms.fs, its gate slot_t13-table-unions-table-arms-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT13TableUnionsTableArms(r *Registry) error {
	_ = r
	return errUnported("t13-table-unions-table-arms")
}
