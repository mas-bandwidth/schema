// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t13-table-unions-table-arms slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT13TableUnionsTableArms is the t13-table-unions-table-arms hook.
func slotT13TableUnionsTableArms(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t13-table-unions-table-arms")
}
