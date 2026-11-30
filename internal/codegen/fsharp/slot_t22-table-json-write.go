package fsharp

// Slot t22-table-json-write (table): the JSON text form, write.
//
// The card that carries this slot replaces installT22TableJsonWrite's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t22-table-json-write.fs, its gate slot_t22-table-json-write-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT22TableJsonWrite(r *Registry) error {
	_ = r
	return errUnported("t22-table-json-write")
}
