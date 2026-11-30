package go2

// slot_t10-table-keyed-arrays.go pre-wires the t10-table-keyed-arrays emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t10-table-keyed-arrays", unimplemented("t10-table-keyed-arrays"))
}
