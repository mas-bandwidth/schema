package gdscript

// slotT20TableMessageForm is slot t20-table-message-form's Carrier: form 2, the message form
// (docs/PORT-GDSCRIPT.md, THE SLOTS; surface table).
//
// Pre-wired at the foundation: it answers errUnported until its card lands.
// The card replaces this function's body, and owns this file,
// runtime/slot_t20-table-message-form.gd and slot_t20-table-message-form_test.go.
func slotT20TableMessageForm() (*Carrier, error) {
	return nil, errUnported("t20-table-message-form")
}
