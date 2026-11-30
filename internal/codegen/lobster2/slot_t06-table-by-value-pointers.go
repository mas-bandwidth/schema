//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t06-table-by-value-pointers", slotT06TableByValuePointers)
}

// slotT06TableByValuePointers is the pre-wired emitter/carrier hook for the t06-table-by-value-pointers slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT06TableByValuePointers() error {
	return slotUnimplemented("t06-table-by-value-pointers")
}
