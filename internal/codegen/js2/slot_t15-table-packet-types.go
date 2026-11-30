//go:build schema_leg_js2

package js2

// slotT15TablePacketTypes is the t15-table-packet-types slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotT15TablePacketTypes = slotHook("t15-table-packet-types")
