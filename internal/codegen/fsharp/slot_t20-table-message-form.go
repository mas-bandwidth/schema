package fsharp

// Slot t20-table-message-form (table): the message form (form byte 2): announcement and batches.
//
// The card that carries this slot replaces installT20TableMessageForm's body: it registers the slot's
// constructs into r (Registry.Field, Item, Decl, TableField, TableAbout) and returns
// nil. Its runtime half is runtime/slot_t20-table-message-form.fs, its gate slot_t20-table-message-form-test.go
// (docs/PORT-FSHARP.md, THE CARD MAP). Until then the slot answers errUnported, and
// every declaration that needs it is refused by name, or PENDING in a partial build.
func installT20TableMessageForm(r *Registry) error {
	_ = r
	return errUnported("t20-table-message-form")
}
