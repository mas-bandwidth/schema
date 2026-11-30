//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t02-table-floats", slotT02TableFloats)
}

// slotT02TableFloats is the pre-wired emitter/carrier hook for the t02-table-floats slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT02TableFloats() error {
	return slotUnimplemented("t02-table-floats")
}
