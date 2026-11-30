package go2

// slot_t09-table-pointer-lists.go pre-wires the t09-table-pointer-lists emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t09-table-pointer-lists", unimplemented("t09-table-pointer-lists"))
}
