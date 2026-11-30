package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t08-table-unbounded-lists: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitTableUnboundedLists(u *ir.Unit) error {
	_ = u
	return errUnported("t08-table-unbounded-lists")
}
