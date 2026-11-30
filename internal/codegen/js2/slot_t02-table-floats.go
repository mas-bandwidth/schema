//go:build schema_leg_js2

package js2

// slotT02TableFloats is the t02-table-floats slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT02TableFloats = slotHook("t02-table-floats")
