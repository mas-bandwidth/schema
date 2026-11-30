package gdscript

// slotP03RangedInt is slot p03-ranged-int's Carrier: packet ranged integers ([min, max], every width up to 64) and the int_relative runtime op
// (docs/PORT-GDSCRIPT.md, THE SLOTS; surface packet).
//
// Pre-wired at the foundation: it answers errUnported until its card lands.
// The card replaces this function's body, and owns this file,
// runtime/slot_p03-ranged-int.gd and slot_p03-ranged-int_test.go.
func slotP03RangedInt() (*Carrier, error) {
	return nil, errUnported("p03-ranged-int")
}
