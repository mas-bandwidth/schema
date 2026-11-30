package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot f02-fixed-form-evolution: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitFixedFormEvolution(u *ir.Unit) error {
	_ = u
	return errUnported("f02-fixed-form-evolution")
}
