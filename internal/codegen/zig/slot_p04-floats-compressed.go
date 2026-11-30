package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot p04-floats-compressed: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitFloatsCompressed(u *ir.Unit) error {
	_ = u
	return errUnported("p04-floats-compressed")
}
