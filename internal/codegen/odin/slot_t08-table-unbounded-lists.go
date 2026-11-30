package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t08-table-unbounded-lists: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTableUnboundedLists(u *ir.Unit) error {
	_ = u
	return errUnported("t08-table-unbounded-lists")
}
