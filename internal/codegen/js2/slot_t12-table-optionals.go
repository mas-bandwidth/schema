//go:build schema_leg_js2

package js2

// slotT12TableOptionals is the t12-table-optionals slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT12TableOptionals = slotHook("t12-table-optionals")
