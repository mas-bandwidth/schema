package fsharp

// Slot t18-table-widening-evolution (table): the one widening rule and variable-form evolution.
//
// The card that carries this slot replaces installT18TableWideningEvolution's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t18-table-widening-evolution.fs, its gate slot_t18-table-widening-evolution-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT18TableWideningEvolution(r *Registry) error {
	_ = r
	return errUnported("t18-table-widening-evolution")
}
