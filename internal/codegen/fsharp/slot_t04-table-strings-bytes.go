package fsharp

// Slot t04-table-strings-bytes (table): string(N) and bytes(N) on the variable wire.
//
// The card that carries this slot replaces installT04TableStringsBytes's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t04-table-strings-bytes.fs, its gate slot_t04-table-strings-bytes-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT04TableStringsBytes(r *Registry) error {
	_ = r
	return errUnported("t04-table-strings-bytes")
}
