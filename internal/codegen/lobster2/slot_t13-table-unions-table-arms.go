//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t13-table-unions-table-arms", slotT13TableUnionsTableArms)
}

// slotT13TableUnionsTableArms is the pre-wired emitter/carrier hook for the t13-table-unions-table-arms slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT13TableUnionsTableArms() error {
	return slotUnimplemented("t13-table-unions-table-arms")
}
