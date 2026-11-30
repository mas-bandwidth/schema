package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t03-table-int128-fixed: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitTableInt128Fixed(u *ir.Unit) error {
	_ = u
	return errUnported("t03-table-int128-fixed")
}
