//go:build schema_leg_js2

package js2

// slotT04TableStringsBytes is the t04-table-strings-bytes slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT04TableStringsBytes = slotHook("t04-table-strings-bytes")
