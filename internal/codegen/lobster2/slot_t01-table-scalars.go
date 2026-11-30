//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t01-table-scalars", slotT01TableScalars)
}

// slotT01TableScalars is the pre-wired emitter/carrier hook for the t01-table-scalars slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT01TableScalars() error {
	return slotUnimplemented("t01-table-scalars")
}
