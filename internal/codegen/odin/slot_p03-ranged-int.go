package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot p03-ranged-int: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitRangedInt(u *ir.Unit) error {
	_ = u
	return errUnported("p03-ranged-int")
}
