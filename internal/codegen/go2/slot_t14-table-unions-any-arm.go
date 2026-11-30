package go2

// slot_t14-table-unions-any-arm.go pre-wires the t14-table-unions-any-arm emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t14-table-unions-any-arm", unimplemented("t14-table-unions-any-arm"))
}
