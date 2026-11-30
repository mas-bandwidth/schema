package fsharp

// Slot t19-table-retain-unknown (table): retain-unknown: load, keep, and save back what this build cannot name.
//
// The card that carries this slot replaces installT19TableRetainUnknown's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t19-table-retain-unknown.fs, its gate slot_t19-table-retain-unknown-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT19TableRetainUnknown(r *Registry) error {
	_ = r
	return errUnported("t19-table-retain-unknown")
}
