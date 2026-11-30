package go2

// slot_p04-floats-compressed.go pre-wires the p04-floats-compressed emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("p04-floats-compressed", unimplemented("p04-floats-compressed"))
}
