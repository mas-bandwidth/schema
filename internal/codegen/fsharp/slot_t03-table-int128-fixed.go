package fsharp

// Slot t03-table-int128-fixed (table): int128, uint128 and fixed/ufixed on the variable wire.
//
// The card that carries this slot replaces installT03TableInt128Fixed's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t03-table-int128-fixed.fs, its gate slot_t03-table-int128-fixed-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT03TableInt128Fixed(r *Registry) error {
	_ = r
	return errUnported("t03-table-int128-fixed")
}
