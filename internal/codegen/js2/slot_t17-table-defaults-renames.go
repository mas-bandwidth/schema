//go:build schema_leg_js2

package js2

// slotT17TableDefaultsRenames is the t17-table-defaults-renames slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT17TableDefaultsRenames = slotHook("t17-table-defaults-renames")
