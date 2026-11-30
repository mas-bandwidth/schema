//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t17-table-defaults-renames", slotT17TableDefaultsRenames)
}

// slotT17TableDefaultsRenames is the pre-wired emitter/carrier hook for the t17-table-defaults-renames slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT17TableDefaultsRenames() error {
	return slotUnimplemented("t17-table-defaults-renames")
}
