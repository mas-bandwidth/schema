//go:build schema_leg_js2

package js2

// slotT20TableMessageForm is the t20-table-message-form slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT20TableMessageForm = slotHook("t20-table-message-form")
