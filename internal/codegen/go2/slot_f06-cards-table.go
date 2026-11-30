package go2

// slot_f06-cards-table.go pre-wires the f06-cards-table emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("f06-cards-table", unimplemented("f06-cards-table"))
}
