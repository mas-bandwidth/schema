package go2

// slot_t13-table-unions-table-arms.go pre-wires the t13-table-unions-table-arms emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t13-table-unions-table-arms", unimplemented("t13-table-unions-table-arms"))
}
