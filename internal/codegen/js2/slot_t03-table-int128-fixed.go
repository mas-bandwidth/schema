//go:build schema_leg_js2

package js2

// slotT03TableInt128Fixed is the t03-table-int128-fixed slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT03TableInt128Fixed = slotHook("t03-table-int128-fixed")
