package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t17-table-defaults-renames: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTableDefaultsRenames(u *ir.Unit) error {
	_ = u
	return errUnported("t17-table-defaults-renames")
}
