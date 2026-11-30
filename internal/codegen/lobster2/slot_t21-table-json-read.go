//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t21-table-json-read", slotT21TableJsonRead)
}

// slotT21TableJsonRead is the pre-wired emitter/carrier hook for the t21-table-json-read slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT21TableJsonRead() error {
	return slotUnimplemented("t21-table-json-read")
}
