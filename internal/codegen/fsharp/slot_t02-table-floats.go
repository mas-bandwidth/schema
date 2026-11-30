package fsharp

// Slot t02-table-floats (table): float32 and float64 on the variable wire (finite only).
//
// The card that carries this slot replaces installT02TableFloats's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t02-table-floats.fs, its gate slot_t02-table-floats-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT02TableFloats(r *Registry) error {
	_ = r
	return errUnported("t02-table-floats")
}
