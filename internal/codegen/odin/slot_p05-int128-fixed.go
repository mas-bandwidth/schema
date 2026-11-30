package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot p05-int128-fixed: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitInt128Fixed(u *ir.Unit) error {
	_ = u
	return errUnported("p05-int128-fixed")
}
