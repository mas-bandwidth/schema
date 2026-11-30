//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("p02-int-bits", slotP02IntBits)
}

// slotP02IntBits is the pre-wired emitter/carrier hook for the p02-int-bits slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotP02IntBits() error {
	return slotUnimplemented("p02-int-bits")
}
