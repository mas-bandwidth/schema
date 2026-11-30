//go:build schema_leg_js2

package js2

// slotT10TableKeyedArrays is the t10-table-keyed-arrays slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT10TableKeyedArrays = slotHook("t10-table-keyed-arrays")
