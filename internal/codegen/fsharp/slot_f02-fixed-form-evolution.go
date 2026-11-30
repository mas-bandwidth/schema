package fsharp

// Slot f02-fixed-form-evolution (fixed): the fixed form's lineage: older layouts from schema.lock.
//
// The card that carries this slot replaces installF02FixedFormEvolution's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_f02-fixed-form-evolution.fs, its gate slot_f02-fixed-form-evolution-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installF02FixedFormEvolution(r *Registry) error {
	_ = r
	return errUnported("f02-fixed-form-evolution")
}
