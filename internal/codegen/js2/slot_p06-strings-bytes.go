//go:build schema_leg_js2

package js2

// slotP06StringsBytes is the p06-strings-bytes slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotP06StringsBytes = slotHook("p06-strings-bytes")
