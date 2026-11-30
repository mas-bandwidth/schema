//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("p07-packet-arrays", slotP07PacketArrays)
}

// slotP07PacketArrays is the pre-wired emitter/carrier hook for the p07-packet-arrays slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotP07PacketArrays() error {
	return slotUnimplemented("p07-packet-arrays")
}
