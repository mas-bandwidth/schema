package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t07-table-fixed-counted-arrays: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTableFixedCountedArrays(u *ir.Unit) error {
	_ = u
	return errUnported("t07-table-fixed-counted-arrays")
}
