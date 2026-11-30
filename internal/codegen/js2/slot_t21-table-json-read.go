//go:build schema_leg_js2

package js2

// slotT21TableJsonRead is the t21-table-json-read slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT21TableJsonRead = slotHook("t21-table-json-read")
