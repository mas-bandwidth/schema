package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t19-table-retain-unknown: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTableRetainUnknown(u *ir.Unit) error {
	_ = u
	return errUnported("t19-table-retain-unknown")
}
