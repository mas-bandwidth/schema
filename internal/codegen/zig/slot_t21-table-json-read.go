package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t21-table-json-read: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitTableJsonRead(u *ir.Unit) error {
	_ = u
	return errUnported("t21-table-json-read")
}
