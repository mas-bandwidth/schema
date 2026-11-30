package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t09-table-pointer-lists: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitTablePointerLists(u *ir.Unit) error {
	_ = u
	return errUnported("t09-table-pointer-lists")
}
