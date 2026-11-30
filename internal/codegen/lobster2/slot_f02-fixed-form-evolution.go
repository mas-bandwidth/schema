//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("f02-fixed-form-evolution", slotF02FixedFormEvolution)
}

// slotF02FixedFormEvolution is the pre-wired emitter/carrier hook for the f02-fixed-form-evolution slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotF02FixedFormEvolution() error {
	return slotUnimplemented("f02-fixed-form-evolution")
}
