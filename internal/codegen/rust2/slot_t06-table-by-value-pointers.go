// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t06-table-by-value-pointers slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT06TableByValuePointers is the t06-table-by-value-pointers hook.
func slotT06TableByValuePointers(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t06-table-by-value-pointers")
}
