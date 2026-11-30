//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("f01-fixed-form-core", slotF01FixedFormCore)
}

// slotF01FixedFormCore is the pre-wired emitter/carrier hook for the f01-fixed-form-core slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotF01FixedFormCore() error {
	return slotUnimplemented("f01-fixed-form-core")
}
