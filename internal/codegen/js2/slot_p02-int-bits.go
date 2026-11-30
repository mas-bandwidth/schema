//go:build schema_leg_js2

package js2

// slotP02IntBits is the p02-int-bits slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotP02IntBits = slotHook("p02-int-bits")
