// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t08-table-unbounded-lists slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT08TableUnboundedLists is the t08-table-unbounded-lists hook.
func slotT08TableUnboundedLists(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t08-table-unbounded-lists")
}
