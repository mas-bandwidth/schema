// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t12-table-optionals slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT12TableOptionals is the t12-table-optionals hook.
func slotT12TableOptionals(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t12-table-optionals")
}
