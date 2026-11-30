//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("p06-strings-bytes", slotP06StringsBytes)
}

// slotP06StringsBytes is the pre-wired emitter/carrier hook for the p06-strings-bytes slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotP06StringsBytes() error {
	return slotUnimplemented("p06-strings-bytes")
}
