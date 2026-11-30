//go:build schema_leg_js2

package js2

// slotF06CardsTable is the f06-cards-table slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotF06CardsTable = slotHook("f06-cards-table")
