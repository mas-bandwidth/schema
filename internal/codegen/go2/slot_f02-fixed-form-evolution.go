package go2

// slot_f02-fixed-form-evolution.go pre-wires the f02-fixed-form-evolution emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("f02-fixed-form-evolution", unimplemented("f02-fixed-form-evolution"))
}
