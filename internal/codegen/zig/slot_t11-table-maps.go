package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t11-table-maps: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitTableMaps(u *ir.Unit) error {
	_ = u
	return errUnported("t11-table-maps")
}
