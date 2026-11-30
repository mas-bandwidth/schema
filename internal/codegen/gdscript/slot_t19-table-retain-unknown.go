package gdscript

// slotT19TableRetainUnknown is slot t19-table-retain-unknown's Carrier: LoadRetain / SaveRetain: unknown fields kept and re-saved
// (docs/PORT-GDSCRIPT.md, THE SLOTS; surface table).
//
// Pre-wired at the foundation: it answers errUnported until its card lands.
// The card replaces this function's body, and owns this file,
// runtime/slot_t19-table-retain-unknown.gd and slot_t19-table-retain-unknown_test.go.
func slotT19TableRetainUnknown() (*Carrier, error) {
	return nil, errUnported("t19-table-retain-unknown")
}
