package go2

// slot_p03-ranged-int.go pre-wires the p03-ranged-int emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("p03-ranged-int", unimplemented("p03-ranged-int"))
}
