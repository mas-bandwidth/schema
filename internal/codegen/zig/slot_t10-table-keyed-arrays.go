package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t10-table-keyed-arrays: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitTableKeyedArrays(u *ir.Unit) error {
	_ = u
	return errUnported("t10-table-keyed-arrays")
}
