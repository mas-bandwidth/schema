package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t05-table-blobs: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTableBlobs(u *ir.Unit) error {
	_ = u
	return errUnported("t05-table-blobs")
}
