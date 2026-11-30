package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t19-table-retain-unknown: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitTableRetainUnknown(u *ir.Unit) error {
	_ = u
	return errUnported("t19-table-retain-unknown")
}
