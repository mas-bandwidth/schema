//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t14-table-unions-any-arm", slotT14TableUnionsAnyArm)
}

// slotT14TableUnionsAnyArm is the pre-wired emitter/carrier hook for the t14-table-unions-any-arm slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT14TableUnionsAnyArm() error {
	return slotUnimplemented("t14-table-unions-any-arm")
}
