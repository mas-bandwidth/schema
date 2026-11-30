package go2

// slot_f05-reflection-descriptors.go pre-wires the f05-reflection-descriptors emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("f05-reflection-descriptors", unimplemented("f05-reflection-descriptors"))
}
