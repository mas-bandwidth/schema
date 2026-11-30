//go:build schema_leg_js2

package js2

// slotF03BlockForm is the f03-block-form slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotF03BlockForm = slotHook("f03-block-form")
