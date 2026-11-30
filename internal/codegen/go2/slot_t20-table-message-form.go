package go2

// slot_t20-table-message-form.go pre-wires the t20-table-message-form emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t20-table-message-form", unimplemented("t20-table-message-form"))
}
