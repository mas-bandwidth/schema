package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot p03-ranged-int: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitRangedInt(u *ir.Unit) error {
	_ = u
	return errUnported("p03-ranged-int")
}
