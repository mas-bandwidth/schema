//go:build schema_leg_js2

package js2

// slotP01ConstEnumFlags is the p01-const-enum-flags slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotP01ConstEnumFlags = slotHook("p01-const-enum-flags")
