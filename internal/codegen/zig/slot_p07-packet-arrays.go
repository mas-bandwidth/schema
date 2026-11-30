package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot p07-packet-arrays: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitPacketArrays(u *ir.Unit) error {
	_ = u
	return errUnported("p07-packet-arrays")
}
