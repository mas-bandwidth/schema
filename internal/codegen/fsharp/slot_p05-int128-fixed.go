package fsharp

// Slot p05-int128-fixed (packet): int128 and uint128, and fixed(I, F) / ufixed(I, F).
//
// The card that carries this slot replaces installP05Int128Fixed's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_p05-int128-fixed.fs, its gate slot_p05-int128-fixed-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installP05Int128Fixed(r *Registry) error {
	_ = r
	return errUnported("p05-int128-fixed")
}
