//go:build schema_leg_js2

package js2

// slotT05TableBlobs is the t05-table-blobs slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT05TableBlobs = slotHook("t05-table-blobs")
