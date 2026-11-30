//go:build schema_leg_js2

package js2

// slotT22TableJsonWrite is the t22-table-json-write slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT22TableJsonWrite = slotHook("t22-table-json-write")
