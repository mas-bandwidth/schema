package go2

// slot_t03-table-int128-fixed.go pre-wires the t03-table-int128-fixed emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t03-table-int128-fixed", unimplemented("t03-table-int128-fixed"))
}
