package go2

// slot_t01-table-scalars.go pre-wires the t01-table-scalars emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t01-table-scalars", unimplemented("t01-table-scalars"))
}
