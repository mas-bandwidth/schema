package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t18-table-widening-evolution: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitTableWideningEvolution(u *ir.Unit) error {
	_ = u
	return errUnported("t18-table-widening-evolution")
}
