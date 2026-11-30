// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t09-table-pointer-lists slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT09TablePointerLists is the t09-table-pointer-lists hook.
func slotT09TablePointerLists(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t09-table-pointer-lists")
}
