package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t06-table-by-value-pointers: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitTableByValuePointers(u *ir.Unit) error {
	_ = u
	return errUnported("t06-table-by-value-pointers")
}
