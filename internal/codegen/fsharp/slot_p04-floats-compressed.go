package fsharp

// Slot p04-floats-compressed (packet): float32 and float64 (bit exact, finite only) and the compressed float.
//
// The card that carries this slot replaces installP04FloatsCompressed's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_p04-floats-compressed.fs, its gate slot_p04-floats-compressed-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installP04FloatsCompressed(r *Registry) error {
	_ = r
	return errUnported("p04-floats-compressed")
}
