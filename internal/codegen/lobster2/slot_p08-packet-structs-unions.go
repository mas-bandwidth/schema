//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("p08-packet-structs-unions", slotP08PacketStructsUnions)
}

// slotP08PacketStructsUnions is the pre-wired emitter/carrier hook for the p08-packet-structs-unions slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotP08PacketStructsUnions() error {
	return slotUnimplemented("p08-packet-structs-unions")
}
