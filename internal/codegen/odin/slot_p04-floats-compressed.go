package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot p04-floats-compressed: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitFloatsCompressed(u *ir.Unit) error {
	_ = u
	return errUnported("p04-floats-compressed")
}
