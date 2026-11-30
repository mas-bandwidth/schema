package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot f05-reflection-descriptors: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitReflectionDescriptors(u *ir.Unit) error {
	_ = u
	return errUnported("f05-reflection-descriptors")
}
