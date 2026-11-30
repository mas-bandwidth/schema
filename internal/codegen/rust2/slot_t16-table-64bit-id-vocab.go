// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t16-table-64bit-id-vocab slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT16Table64bitIdVocab is the t16-table-64bit-id-vocab hook.
func slotT16Table64bitIdVocab(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t16-table-64bit-id-vocab")
}
