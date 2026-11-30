package go2

// slot_p02-int-bits.go pre-wires the p02-int-bits emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("p02-int-bits", unimplemented("p02-int-bits"))
}
