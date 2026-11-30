//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t11-table-maps", slotT11TableMaps)
}

// slotT11TableMaps is the pre-wired emitter/carrier hook for the t11-table-maps slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT11TableMaps() error {
	return slotUnimplemented("t11-table-maps")
}
