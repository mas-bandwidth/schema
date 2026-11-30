package go2

// slot_t22-table-json-write.go pre-wires the t22-table-json-write emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t22-table-json-write", unimplemented("t22-table-json-write"))
}
