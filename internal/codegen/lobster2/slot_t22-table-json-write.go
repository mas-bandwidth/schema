//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t22-table-json-write", slotT22TableJsonWrite)
}

// slotT22TableJsonWrite is the pre-wired emitter/carrier hook for the t22-table-json-write slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT22TableJsonWrite() error {
	return slotUnimplemented("t22-table-json-write")
}
