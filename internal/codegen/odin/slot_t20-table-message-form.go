package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t20-table-message-form: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTableMessageForm(u *ir.Unit) error {
	_ = u
	return errUnported("t20-table-message-form")
}
