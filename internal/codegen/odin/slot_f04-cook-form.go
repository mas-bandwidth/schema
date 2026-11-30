package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot f04-cook-form: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitCookForm(u *ir.Unit) error {
	_ = u
	return errUnported("f04-cook-form")
}
