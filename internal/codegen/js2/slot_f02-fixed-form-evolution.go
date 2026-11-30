//go:build schema_leg_js2

package js2

// slotF02FixedFormEvolution is the f02-fixed-form-evolution slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotF02FixedFormEvolution = slotHook("f02-fixed-form-evolution")
