package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot p06-strings-bytes: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitStringsBytes(u *ir.Unit) error {
	_ = u
	return errUnported("p06-strings-bytes")
}
