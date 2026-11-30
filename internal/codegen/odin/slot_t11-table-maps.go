package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t11-table-maps: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTableMaps(u *ir.Unit) error {
	_ = u
	return errUnported("t11-table-maps")
}
