//go:build schema_leg_lobster2

package lobster2

func init() {
	registerSlot("t05-table-blobs", slotT05TableBlobs)
}

// slotT05TableBlobs is the pre-wired emitter/carrier hook for the t05-table-blobs slot. At
// base it returns slotUnimplemented, so the emitter refuses exactly the
// construct this slot names and nothing it does not.
func slotT05TableBlobs() error {
	return slotUnimplemented("t05-table-blobs")
}
