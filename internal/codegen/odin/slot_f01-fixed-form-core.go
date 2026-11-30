package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot f01-fixed-form-core: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitFixedFormCore(u *ir.Unit) error {
	_ = u
	return errUnported("f01-fixed-form-core")
}
