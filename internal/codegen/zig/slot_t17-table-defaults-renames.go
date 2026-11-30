package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t17-table-defaults-renames: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitTableDefaultsRenames(u *ir.Unit) error {
	_ = u
	return errUnported("t17-table-defaults-renames")
}
