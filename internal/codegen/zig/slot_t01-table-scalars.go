package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t01-table-scalars: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitTableScalars(u *ir.Unit) error {
	_ = u
	return errUnported("t01-table-scalars")
}
