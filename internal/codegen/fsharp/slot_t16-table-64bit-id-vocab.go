package fsharp

// Slot t16-table-64bit-id-vocab (table): the 64-bit id table and vocabulary rules (first use, distinctness, the 4096 bound, id capacity).
//
// The card that carries this slot replaces installT16Table64bitIdVocab's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t16-table-64bit-id-vocab.fs, its gate slot_t16-table-64bit-id-vocab-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT16Table64bitIdVocab(r *Registry) error {
	_ = r
	return errUnported("t16-table-64bit-id-vocab")
}
