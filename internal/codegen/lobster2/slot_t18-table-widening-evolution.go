//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t18-table-widening-evolution", slotT18TableWideningEvolution)
}

// slotT18TableWideningEvolution is the pre-wired emitter/carrier hook for the t18-table-widening-evolution slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT18TableWideningEvolution() error {
	return slotUnimplemented("t18-table-widening-evolution")
}
