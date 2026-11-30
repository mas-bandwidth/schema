//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("f03-block-form", slotF03BlockForm)
}

// slotF03BlockForm is the pre-wired emitter/carrier hook for the f03-block-form slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotF03BlockForm() error {
	return slotUnimplemented("f03-block-form")
}
