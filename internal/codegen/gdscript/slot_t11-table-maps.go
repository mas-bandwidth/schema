package gdscript

// slotT11TableMaps is slot t11-table-maps's Carrier: table map[K]V
// (docs/PORT-GDSCRIPT.md, THE SLOTS; surface table).
//
// Pre-wired at the foundation: it answers errUnported until its card lands.
// The card replaces this function's body, and owns this file,
// runtime/slot_t11-table-maps.gd and slot_t11-table-maps_test.go.
func slotT11TableMaps() (*Carrier, error) {
	return nil, errUnported("t11-table-maps")
}
