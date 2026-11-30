// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t22-table-json-write slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT22TableJsonWrite is the t22-table-json-write hook.
func slotT22TableJsonWrite(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t22-table-json-write")
}
