//go:build schema_leg_js2

package js2

// slotP08PacketStructsUnions is the p08-packet-structs-unions slot's pre-wired emitter/carrier hook. At base it
// returns ErrSlotUnimplemented for the slot; the slot's card fills the hook in.
var slotP08PacketStructsUnions = slotHook("p08-packet-structs-unions")
