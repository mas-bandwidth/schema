package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t06-table-by-value-pointers: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTableByValuePointers(u *ir.Unit) error {
	_ = u
	return errUnported("t06-table-by-value-pointers")
}
