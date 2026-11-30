package fsharp

// Slot f03-block-form (fixed): the block accelerator (SCHMABLK).
//
// The card that carries this slot replaces installF03BlockForm's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_f03-block-form.fs, its gate slot_f03-block-form-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installF03BlockForm(r *Registry) error {
	_ = r
	return errUnported("f03-block-form")
}
