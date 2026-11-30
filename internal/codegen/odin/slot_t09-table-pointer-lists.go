package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t09-table-pointer-lists: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTablePointerLists(u *ir.Unit) error {
	_ = u
	return errUnported("t09-table-pointer-lists")
}
