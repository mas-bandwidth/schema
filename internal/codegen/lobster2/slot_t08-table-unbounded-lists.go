//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t08-table-unbounded-lists", slotT08TableUnboundedLists)
}

// slotT08TableUnboundedLists is the pre-wired emitter/carrier hook for the t08-table-unbounded-lists slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT08TableUnboundedLists() error {
	return slotUnimplemented("t08-table-unbounded-lists")
}
