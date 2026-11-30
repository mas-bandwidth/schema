package go2

// slot_f03-block-form.go pre-wires the f03-block-form emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("f03-block-form", unimplemented("f03-block-form"))
}
