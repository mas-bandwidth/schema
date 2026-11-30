package gdscript

// slotT21TableJsonRead is slot t21-table-json-read's Carrier: the text form, read (FromJson)
// (docs/PORT-GDSCRIPT.md, THE SLOTS; surface table).
//
// Pre-wired at the foundation: it answers errUnported until its card lands.
// The card replaces this function's body, and owns this file,
// runtime/slot_t21-table-json-read.gd and slot_t21-table-json-read_test.go.
func slotT21TableJsonRead() (*Carrier, error) {
	return nil, errUnported("t21-table-json-read")
}
