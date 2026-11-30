//go:build schema_leg_js2

package js2

// slotF01FixedFormCore is the f01-fixed-form-core slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotF01FixedFormCore = slotHook("f01-fixed-form-core")
