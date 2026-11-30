package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot p08-packet-structs-unions: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitPacketStructsUnions(u *ir.Unit) error {
	_ = u
	return errUnported("p08-packet-structs-unions")
}
