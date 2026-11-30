//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t16-table-64bit-id-vocab", slotT16Table64bitIdVocab)
}

// slotT16Table64bitIdVocab is the pre-wired emitter/carrier hook for the t16-table-64bit-id-vocab slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT16Table64bitIdVocab() error {
	return slotUnimplemented("t16-table-64bit-id-vocab")
}
