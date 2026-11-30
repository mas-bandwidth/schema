package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot p06-strings-bytes: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitStringsBytes(u *ir.Unit) error {
	_ = u
	return errUnported("p06-strings-bytes")
}
