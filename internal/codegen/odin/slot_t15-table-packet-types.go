package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t15-table-packet-types: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTablePacketTypes(u *ir.Unit) error {
	_ = u
	return errUnported("t15-table-packet-types")
}
