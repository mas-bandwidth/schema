package go2

// slot_t08-table-unbounded-lists.go pre-wires the t08-table-unbounded-lists emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t08-table-unbounded-lists", unimplemented("t08-table-unbounded-lists"))
}
