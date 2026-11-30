// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t11-table-maps slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT11TableMaps is the t11-table-maps hook.
func slotT11TableMaps(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t11-table-maps")
}
