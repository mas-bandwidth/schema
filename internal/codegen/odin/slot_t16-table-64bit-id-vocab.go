package odin

import "github.com/mas-bandwidth/schema/v3/ir"

// Slot t16-table-64bit-id-vocab: emitter hook, pre-wired by the foundation; refuses by name at base.

func emitTable64bitIdVocab(u *ir.Unit) error {
	_ = u
	return errUnported("t16-table-64bit-id-vocab")
}
