// Package rust2 emits the rust2 target (see rust2.go). This file is the
// p01-const-enum-flags slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotP01ConstEnumFlags is the p01-const-enum-flags hook.
func slotP01ConstEnumFlags(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("p01-const-enum-flags")
}
