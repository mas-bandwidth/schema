package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t21-table-json-read: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTableJsonRead(u *ir.Unit) error {
	_ = u
	return errUnported("t21-table-json-read")
}
