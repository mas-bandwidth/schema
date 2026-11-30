package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t12-table-optionals: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitTableOptionals(u *ir.Unit) error {
	_ = u
	return errUnported("t12-table-optionals")
}
