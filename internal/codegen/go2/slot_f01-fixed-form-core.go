package go2

// slot_f01-fixed-form-core.go pre-wires the f01-fixed-form-core emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("f01-fixed-form-core", unimplemented("f01-fixed-form-core"))
}
