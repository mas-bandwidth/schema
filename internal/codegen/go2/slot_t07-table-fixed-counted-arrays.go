package go2

// slot_t07-table-fixed-counted-arrays.go pre-wires the t07-table-fixed-counted-arrays emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t07-table-fixed-counted-arrays", unimplemented("t07-table-fixed-counted-arrays"))
}
