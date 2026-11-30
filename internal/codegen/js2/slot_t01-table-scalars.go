//go:build schema_leg_js2

package js2

// slotT01TableScalars is the t01-table-scalars slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT01TableScalars = slotHook("t01-table-scalars")
