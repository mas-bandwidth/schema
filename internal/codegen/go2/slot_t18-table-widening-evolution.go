package go2

// slot_t18-table-widening-evolution.go pre-wires the t18-table-widening-evolution emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t18-table-widening-evolution", unimplemented("t18-table-widening-evolution"))
}
