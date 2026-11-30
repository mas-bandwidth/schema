//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t07-table-fixed-counted-arrays", slotT07TableFixedCountedArrays)
}

// slotT07TableFixedCountedArrays is the pre-wired emitter/carrier hook for the t07-table-fixed-counted-arrays slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT07TableFixedCountedArrays() error {
	return slotUnimplemented("t07-table-fixed-counted-arrays")
}
