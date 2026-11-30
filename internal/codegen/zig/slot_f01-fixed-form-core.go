package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot f01-fixed-form-core: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitFixedFormCore(u *ir.Unit) error {
	_ = u
	return errUnported("f01-fixed-form-core")
}
