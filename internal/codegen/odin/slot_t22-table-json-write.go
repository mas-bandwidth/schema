package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t22-table-json-write: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTableJsonWrite(u *ir.Unit) error {
	_ = u
	return errUnported("t22-table-json-write")
}
