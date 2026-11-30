//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t10-table-keyed-arrays", slotT10TableKeyedArrays)
}

// slotT10TableKeyedArrays is the pre-wired emitter/carrier hook for the t10-table-keyed-arrays slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT10TableKeyedArrays() error {
	return slotUnimplemented("t10-table-keyed-arrays")
}
