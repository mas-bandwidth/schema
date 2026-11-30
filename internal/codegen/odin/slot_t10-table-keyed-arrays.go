package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t10-table-keyed-arrays: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTableKeyedArrays(u *ir.Unit) error {
	_ = u
	return errUnported("t10-table-keyed-arrays")
}
