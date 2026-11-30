//go:build schema_leg_js2

package js2

// slotT08TableUnboundedLists is the t08-table-unbounded-lists slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT08TableUnboundedLists = slotHook("t08-table-unbounded-lists")
