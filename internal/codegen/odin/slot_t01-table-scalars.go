package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t01-table-scalars: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTableScalars(u *ir.Unit) error {
	_ = u
	return errUnported("t01-table-scalars")
}
