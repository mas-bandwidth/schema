package gdscript

// slotP02IntBits is slot p02-int-bits's Carrier: packet signed bare intN, bits(N) and timestamp fields
// (docs/PORT-GDSCRIPT.md, THE SLOTS; surface packet).
//
// Pre-wired at the foundation: it answers errUnported until its card lands.
// The card replaces this function's body, and owns this file,
// runtime/slot_p02-int-bits.gd and slot_p02-int-bits_test.go.
func slotP02IntBits() (*Carrier, error) {
	return nil, errUnported("p02-int-bits")
}
