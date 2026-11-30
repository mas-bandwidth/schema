package fsharp

// Slot p06-strings-bytes (packet): string(N) (strict UTF-8) and bytes(N).
//
// The card that carries this slot replaces installP06StringsBytes's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_p06-strings-bytes.fs, its gate slot_p06-strings-bytes-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installP06StringsBytes(r *Registry) error {
	_ = r
	return errUnported("p06-strings-bytes")
}
