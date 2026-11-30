package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t18-table-widening-evolution: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTableWideningEvolution(u *ir.Unit) error {
	_ = u
	return errUnported("t18-table-widening-evolution")
}
