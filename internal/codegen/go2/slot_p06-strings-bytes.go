package go2

// slot_p06-strings-bytes.go pre-wires the p06-strings-bytes emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("p06-strings-bytes", unimplemented("p06-strings-bytes"))
}
