//go:build schema_leg_js2

package js2

// slotP03RangedInt is the p03-ranged-int slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotP03RangedInt = slotHook("p03-ranged-int")
