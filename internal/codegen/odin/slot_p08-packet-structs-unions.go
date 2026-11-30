package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot p08-packet-structs-unions: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitPacketStructsUnions(u *ir.Unit) error {
	_ = u
	return errUnported("p08-packet-structs-unions")
}
