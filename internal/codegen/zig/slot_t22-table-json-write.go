package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t22-table-json-write: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitTableJsonWrite(u *ir.Unit) error {
	_ = u
	return errUnported("t22-table-json-write")
}
