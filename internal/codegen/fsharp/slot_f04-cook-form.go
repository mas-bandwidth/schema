package fsharp

// Slot f04-cook-form (fixed): the cooked form (SCHMCOOK).
//
// The card that carries this slot replaces installF04CookForm's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_f04-cook-form.fs, its gate slot_f04-cook-form-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installF04CookForm(r *Registry) error {
	_ = r
	return errUnported("f04-cook-form")
}
