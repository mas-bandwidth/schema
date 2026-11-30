package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot p02-int-bits: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitIntBits(u *ir.Unit) error {
	_ = u
	return errUnported("p02-int-bits")
}
