package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot f04-cook-form: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitCookForm(u *ir.Unit) error {
	_ = u
	return errUnported("f04-cook-form")
}
