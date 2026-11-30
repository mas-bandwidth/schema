//go:build schema_leg_js2

package js2

// slotT07TableFixedCountedArrays is the t07-table-fixed-counted-arrays slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT07TableFixedCountedArrays = slotHook("t07-table-fixed-counted-arrays")
