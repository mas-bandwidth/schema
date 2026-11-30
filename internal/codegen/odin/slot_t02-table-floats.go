package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t02-table-floats: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTableFloats(u *ir.Unit) error {
	_ = u
	return errUnported("t02-table-floats")
}
