//go:build schema_leg_js2

package js2

// slotT06TableByValuePointers is the t06-table-by-value-pointers slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT06TableByValuePointers = slotHook("t06-table-by-value-pointers")
