package go2

// slot_t16-table-64bit-id-vocab.go pre-wires the t16-table-64bit-id-vocab emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t16-table-64bit-id-vocab", unimplemented("t16-table-64bit-id-vocab"))
}
