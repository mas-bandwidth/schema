//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("p01-const-enum-flags", slotP01ConstEnumFlags)
}

// slotP01ConstEnumFlags is the pre-wired emitter/carrier hook for the p01-const-enum-flags slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotP01ConstEnumFlags() error {
	return slotUnimplemented("p01-const-enum-flags")
}
