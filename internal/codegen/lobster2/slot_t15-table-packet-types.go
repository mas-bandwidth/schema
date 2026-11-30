//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t15-table-packet-types", slotT15TablePacketTypes)
}

// slotT15TablePacketTypes is the pre-wired emitter/carrier hook for the t15-table-packet-types slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT15TablePacketTypes() error {
	return slotUnimplemented("t15-table-packet-types")
}
