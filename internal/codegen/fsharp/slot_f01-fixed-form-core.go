package fsharp

// Slot f01-fixed-form-core (fixed): the fixed form (form byte 3): layout, record, load and save.
//
// The card that carries this slot replaces installF01FixedFormCore's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_f01-fixed-form-core.fs, its gate slot_f01-fixed-form-core-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installF01FixedFormCore(r *Registry) error {
	_ = r
	return errUnported("f01-fixed-form-core")
}
