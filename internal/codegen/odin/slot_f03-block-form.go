package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot f03-block-form: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitBlockForm(u *ir.Unit) error {
	_ = u
	return errUnported("f03-block-form")
}
