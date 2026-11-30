package go2

// slot_p08-packet-structs-unions.go pre-wires the p08-packet-structs-unions emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("p08-packet-structs-unions", unimplemented("p08-packet-structs-unions"))
}
