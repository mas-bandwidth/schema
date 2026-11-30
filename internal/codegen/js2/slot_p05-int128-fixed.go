//go:build schema_leg_js2

package js2

// slotP05Int128Fixed is the p05-int128-fixed slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotP05Int128Fixed = slotHook("p05-int128-fixed")
