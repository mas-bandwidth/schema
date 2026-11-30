package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t14-table-unions-any-arm: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitTableUnionsAnyArm(u *ir.Unit) error {
	_ = u
	return errUnported("t14-table-unions-any-arm")
}
