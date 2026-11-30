//go:build schema_leg_js2

package js2

// slotT19TableRetainUnknown is the t19-table-retain-unknown slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT19TableRetainUnknown = slotHook("t19-table-retain-unknown")
