// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t01-table-scalars slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT01TableScalars is the t01-table-scalars hook.
func slotT01TableScalars(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t01-table-scalars")
}
