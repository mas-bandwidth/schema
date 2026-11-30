//go:build schema_leg_js2

package js2

// slotT18TableWideningEvolution is the t18-table-widening-evolution slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT18TableWideningEvolution = slotHook("t18-table-widening-evolution")
