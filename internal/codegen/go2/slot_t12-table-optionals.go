package go2

// slot_t12-table-optionals.go pre-wires the t12-table-optionals emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t12-table-optionals", unimplemented("t12-table-optionals"))
}
