package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot p01-const-enum-flags: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitConstEnumFlags(u *ir.Unit) error {
	_ = u
	return errUnported("p01-const-enum-flags")
}
