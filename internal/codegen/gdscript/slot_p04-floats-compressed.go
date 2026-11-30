package gdscript

// slotP04FloatsCompressed is slot p04-floats-compressed's Carrier: packet float32, float64 and compressed float fields
// (docs/PORT-GDSCRIPT.md, THE SLOTS; surface packet).
//
// Pre-wired at the foundation: it answers errUnported until its card lands.
// The card replaces this function's body, and owns this file,
// runtime/slot_p04-floats-compressed.gd and slot_p04-floats-compressed_test.go.
func slotP04FloatsCompressed() (*Carrier, error) {
	return nil, errUnported("p04-floats-compressed")
}
