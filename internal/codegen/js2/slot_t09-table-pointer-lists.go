//go:build schema_leg_js2

package js2

// slotT09TablePointerLists is the t09-table-pointer-lists slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT09TablePointerLists = slotHook("t09-table-pointer-lists")
