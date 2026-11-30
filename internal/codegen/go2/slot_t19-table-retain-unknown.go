package go2

// slot_t19-table-retain-unknown.go pre-wires the t19-table-retain-unknown emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t19-table-retain-unknown", unimplemented("t19-table-retain-unknown"))
}
