//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t04-table-strings-bytes", slotT04TableStringsBytes)
}

// slotT04TableStringsBytes is the pre-wired emitter/carrier hook for the t04-table-strings-bytes slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT04TableStringsBytes() error {
	return slotUnimplemented("t04-table-strings-bytes")
}
