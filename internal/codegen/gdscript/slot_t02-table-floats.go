package gdscript

// slotT02TableFloats is slot t02-table-floats's Carrier: table float32, float64 and compressed float fields
// (docs/PORT-GDSCRIPT.md, THE SLOTS; surface table).
//
// Pre-wired at the foundation: it answers errUnported until its card lands.
// The card replaces this function's body, and owns this file,
// runtime/slot_t02-table-floats.gd and slot_t02-table-floats_test.go.
func slotT02TableFloats() (*Carrier, error) {
	return nil, errUnported("t02-table-floats")
}
