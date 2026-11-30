package go2

// slot_p07-packet-arrays.go pre-wires the p07-packet-arrays emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("p07-packet-arrays", unimplemented("p07-packet-arrays"))
}
