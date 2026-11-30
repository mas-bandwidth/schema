//go:build schema_leg_js2

package js2

// slotT11TableMaps is the t11-table-maps slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT11TableMaps = slotHook("t11-table-maps")
