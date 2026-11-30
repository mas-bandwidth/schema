//go:build schema_leg_js2

package js2

// slotP04FloatsCompressed is the p04-floats-compressed slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotP04FloatsCompressed = slotHook("p04-floats-compressed")
