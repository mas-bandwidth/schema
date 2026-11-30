package go2

// slot_t04-table-strings-bytes.go pre-wires the t04-table-strings-bytes emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t04-table-strings-bytes", unimplemented("t04-table-strings-bytes"))
}
