// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t02-table-floats slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT02TableFloats is the t02-table-floats hook.
func slotT02TableFloats(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t02-table-floats")
}
