package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot f06-cards-table: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitCardsTable(u *ir.Unit) error {
	_ = u
	return errUnported("f06-cards-table")
}
