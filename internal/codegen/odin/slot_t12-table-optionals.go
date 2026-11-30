package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t12-table-optionals: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTableOptionals(u *ir.Unit) error {
	_ = u
	return errUnported("t12-table-optionals")
}
