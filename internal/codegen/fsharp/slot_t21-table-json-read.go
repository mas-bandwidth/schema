package fsharp

// Slot t21-table-json-read (table): the JSON text form, read.
//
// The card that carries this slot replaces installT21TableJsonRead's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t21-table-json-read.fs, its gate slot_t21-table-json-read-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT21TableJsonRead(r *Registry) error {
	_ = r
	return errUnported("t21-table-json-read")
}
