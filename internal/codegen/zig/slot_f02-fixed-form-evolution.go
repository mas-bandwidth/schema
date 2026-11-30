package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot f02-fixed-form-evolution: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitFixedFormEvolution(u *ir.Unit) error {
	_ = u
	return errUnported("f02-fixed-form-evolution")
}
