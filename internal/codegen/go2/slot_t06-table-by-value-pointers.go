package go2

// slot_t06-table-by-value-pointers.go pre-wires the t06-table-by-value-pointers emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t06-table-by-value-pointers", unimplemented("t06-table-by-value-pointers"))
}
