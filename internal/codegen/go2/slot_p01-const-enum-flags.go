package go2

// slot_p01-const-enum-flags.go pre-wires the p01-const-enum-flags emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("p01-const-enum-flags", unimplemented("p01-const-enum-flags"))
}
