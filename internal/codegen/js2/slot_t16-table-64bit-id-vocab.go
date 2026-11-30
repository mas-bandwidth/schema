//go:build schema_leg_js2

package js2

// slotT16Table64BitIdVocab is the t16-table-64bit-id-vocab slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT16Table64BitIdVocab = slotHook("t16-table-64bit-id-vocab")
