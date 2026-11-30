package gdscript

// slotT04TableStringsBytes is slot t04-table-strings-bytes's Carrier: table string(N) and bytes(N) fields
// (docs/PORT-GDSCRIPT.md, THE SLOTS; surface table).
//
// Pre-wired at the foundation: it answers errUnported until its card lands.
// The card replaces this function's body, and owns this file,
// runtime/slot_t04-table-strings-bytes.gd and slot_t04-table-strings-bytes_test.go.
func slotT04TableStringsBytes() (*Carrier, error) {
	return nil, errUnported("t04-table-strings-bytes")
}
