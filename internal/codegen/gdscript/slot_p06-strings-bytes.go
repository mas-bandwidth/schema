package gdscript

// slotP06StringsBytes is slot p06-strings-bytes's Carrier: packet string(N) and bytes(N) fields
// (docs/PORT-GDSCRIPT.md, THE SLOTS; surface packet).
//
// Pre-wired at the foundation: it answers errUnported until its card lands.
// The card replaces this function's body, and owns this file,
// runtime/slot_p06-strings-bytes.gd and slot_p06-strings-bytes_test.go.
func slotP06StringsBytes() (*Carrier, error) {
	return nil, errUnported("p06-strings-bytes")
}
