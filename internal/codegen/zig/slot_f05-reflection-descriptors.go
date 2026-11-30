package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot f05-reflection-descriptors: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitReflectionDescriptors(u *ir.Unit) error {
	_ = u
	return errUnported("f05-reflection-descriptors")
}
