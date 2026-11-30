//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("p04-floats-compressed", slotP04FloatsCompressed)
}

// slotP04FloatsCompressed is the pre-wired emitter/carrier hook for the p04-floats-compressed slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotP04FloatsCompressed() error {
	return slotUnimplemented("p04-floats-compressed")
}
