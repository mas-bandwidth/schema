package go2

// slot_t21-table-json-read.go pre-wires the t21-table-json-read emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t21-table-json-read", unimplemented("t21-table-json-read"))
}
