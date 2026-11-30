//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("p03-ranged-int", slotP03RangedInt)
}

// slotP03RangedInt is the pre-wired emitter/carrier hook for the p03-ranged-int slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotP03RangedInt() error {
	return slotUnimplemented("p03-ranged-int")
}
