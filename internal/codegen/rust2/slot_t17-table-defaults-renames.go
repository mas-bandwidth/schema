// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t17-table-defaults-renames slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT17TableDefaultsRenames is the t17-table-defaults-renames hook.
func slotT17TableDefaultsRenames(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t17-table-defaults-renames")
}
