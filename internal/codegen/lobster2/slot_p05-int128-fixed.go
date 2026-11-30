//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("p05-int128-fixed", slotP05Int128Fixed)
}

// slotP05Int128Fixed is the pre-wired emitter/carrier hook for the p05-int128-fixed slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotP05Int128Fixed() error {
	return slotUnimplemented("p05-int128-fixed")
}
