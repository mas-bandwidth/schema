package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot p01-const-enum-flags: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitConstEnumFlags(u *ir.Unit) error {
	_ = u
	return errUnported("p01-const-enum-flags")
}
