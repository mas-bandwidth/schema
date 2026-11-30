package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t07-table-fixed-counted-arrays: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitTableFixedCountedArrays(u *ir.Unit) error {
	_ = u
	return errUnported("t07-table-fixed-counted-arrays")
}
