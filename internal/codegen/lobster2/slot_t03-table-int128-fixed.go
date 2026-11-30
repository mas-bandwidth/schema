//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t03-table-int128-fixed", slotT03TableInt128Fixed)
}

// slotT03TableInt128Fixed is the pre-wired emitter/carrier hook for the t03-table-int128-fixed slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT03TableInt128Fixed() error {
	return slotUnimplemented("t03-table-int128-fixed")
}
