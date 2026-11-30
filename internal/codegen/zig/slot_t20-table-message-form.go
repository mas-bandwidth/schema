package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t20-table-message-form: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitTableMessageForm(u *ir.Unit) error {
	_ = u
	return errUnported("t20-table-message-form")
}
