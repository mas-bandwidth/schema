package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t14-table-unions-any-arm: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTableUnionsAnyArm(u *ir.Unit) error {
	_ = u
	return errUnported("t14-table-unions-any-arm")
}
