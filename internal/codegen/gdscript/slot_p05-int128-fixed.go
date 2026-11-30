package gdscript

// slotP05Int128Fixed is slot p05-int128-fixed's Carrier: packet int128/uint128 and fixed/ufixed fields
// (docs/PORT-GDSCRIPT.md, THE SLOTS; surface packet).
//
// Pre-wired at the foundation: it answers errUnported until its card lands.
// The card replaces this function's body, and owns this file,
// runtime/slot_p05-int128-fixed.gd and slot_p05-int128-fixed_test.go.
func slotP05Int128Fixed() (*Carrier, error) {
	return nil, errUnported("p05-int128-fixed")
}
