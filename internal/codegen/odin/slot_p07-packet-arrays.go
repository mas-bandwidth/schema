package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot p07-packet-arrays: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitPacketArrays(u *ir.Unit) error {
	_ = u
	return errUnported("p07-packet-arrays")
}
