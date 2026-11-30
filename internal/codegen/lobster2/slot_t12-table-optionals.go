//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t12-table-optionals", slotT12TableOptionals)
}

// slotT12TableOptionals is the pre-wired emitter/carrier hook for the t12-table-optionals slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT12TableOptionals() error {
	return slotUnimplemented("t12-table-optionals")
}
