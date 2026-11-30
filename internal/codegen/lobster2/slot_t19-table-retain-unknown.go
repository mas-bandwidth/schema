//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t19-table-retain-unknown", slotT19TableRetainUnknown)
}

// slotT19TableRetainUnknown is the pre-wired emitter/carrier hook for the t19-table-retain-unknown slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT19TableRetainUnknown() error {
	return slotUnimplemented("t19-table-retain-unknown")
}
