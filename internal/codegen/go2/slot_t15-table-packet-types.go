package go2

// slot_t15-table-packet-types.go pre-wires the t15-table-packet-types emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t15-table-packet-types", unimplemented("t15-table-packet-types"))
}
