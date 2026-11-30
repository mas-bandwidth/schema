package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t04-table-strings-bytes: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitTableStringsBytes(u *ir.Unit) error {
	_ = u
	return errUnported("t04-table-strings-bytes")
}
