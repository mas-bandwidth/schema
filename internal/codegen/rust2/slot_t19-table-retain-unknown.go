// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t19-table-retain-unknown slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT19TableRetainUnknown is the t19-table-retain-unknown hook.
func slotT19TableRetainUnknown(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t19-table-retain-unknown")
}
