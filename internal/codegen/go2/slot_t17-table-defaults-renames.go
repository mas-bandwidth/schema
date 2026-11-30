package go2

// slot_t17-table-defaults-renames.go pre-wires the t17-table-defaults-renames emitter/carrier hook
// (docs/PORT-GO2.md "THE SLOTS"). At base the hook is unimplemented: it
// refuses a unit by name and blocks nothing outside the slot's own claim.

func init() {
	registerSlot("t17-table-defaults-renames", unimplemented("t17-table-defaults-renames"))
}
