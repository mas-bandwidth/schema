//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("f06-cards-table", slotF06CardsTable)
}

// slotF06CardsTable is the pre-wired emitter/carrier hook for the f06-cards-table slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotF06CardsTable() error {
	return slotUnimplemented("f06-cards-table")
}
