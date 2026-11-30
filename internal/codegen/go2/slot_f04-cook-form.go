package go2

// slot_f04-cook-form.go pre-wires the f04-cook-form emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("f04-cook-form", unimplemented("f04-cook-form"))
}
