package go2

// slot_t02-table-floats.go pre-wires the t02-table-floats emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t02-table-floats", unimplemented("t02-table-floats"))
}
