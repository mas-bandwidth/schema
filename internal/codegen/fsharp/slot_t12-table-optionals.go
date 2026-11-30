package fsharp

// Slot t12-table-optionals (table): optional ?T fields and their presence.
//
// The card that carries this slot replaces installT12TableOptionals's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t12-table-optionals.fs, its gate slot_t12-table-optionals-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT12TableOptionals(r *Registry) error {
	_ = r
	return errUnported("t12-table-optionals")
}
