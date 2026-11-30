package fsharp

// Slot t17-table-defaults-renames (table): field defaults, elision at birth, was renames.
//
// The card that carries this slot replaces installT17TableDefaultsRenames's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t17-table-defaults-renames.fs, its gate slot_t17-table-defaults-renames-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT17TableDefaultsRenames(r *Registry) error {
	_ = r
	return errUnported("t17-table-defaults-renames")
}
