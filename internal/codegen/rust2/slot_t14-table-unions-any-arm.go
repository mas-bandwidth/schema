// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t14-table-unions-any-arm slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT14TableUnionsAnyArm is the t14-table-unions-any-arm hook.
func slotT14TableUnionsAnyArm(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t14-table-unions-any-arm")
}
