package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t04-table-strings-bytes: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTableStringsBytes(u *ir.Unit) error {
	_ = u
	return errUnported("t04-table-strings-bytes")
}
