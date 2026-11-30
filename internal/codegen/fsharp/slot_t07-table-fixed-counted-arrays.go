package fsharp

// Slot t07-table-fixed-counted-arrays (table): [N]T and [Min..N]T arrays (kind 14).
//
// The card that carries this slot replaces installT07TableFixedCountedArrays's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t07-table-fixed-counted-arrays.fs, its gate slot_t07-table-fixed-counted-arrays-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT07TableFixedCountedArrays(r *Registry) error {
	_ = r
	return errUnported("t07-table-fixed-counted-arrays")
}
