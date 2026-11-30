package zig

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t15-table-packet-types: emitter hook, pre-wired by the foundation. The card for
// this slot fills it in; at base it refuses by name.

func emitTablePacketTypes(u *ir.Unit) error {
	_ = u
	return errUnported("t15-table-packet-types")
}
