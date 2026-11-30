package fsharp

// Slot t10-table-keyed-arrays (table): enum-keyed arrays [E]T (kind 16).
//
// The card that carries this slot replaces installT10TableKeyedArrays's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t10-table-keyed-arrays.fs, its gate slot_t10-table-keyed-arrays-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT10TableKeyedArrays(r *Registry) error {
	_ = r
	return errUnported("t10-table-keyed-arrays")
}
