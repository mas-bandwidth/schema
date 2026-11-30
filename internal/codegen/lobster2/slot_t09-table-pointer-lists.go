//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t09-table-pointer-lists", slotT09TablePointerLists)
}

// slotT09TablePointerLists is the pre-wired emitter/carrier hook for the t09-table-pointer-lists slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT09TablePointerLists() error {
	return slotUnimplemented("t09-table-pointer-lists")
}
