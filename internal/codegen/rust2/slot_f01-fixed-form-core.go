// Package rust2 emits the rust2 target (see rust2.go). This file is the
// f01-fixed-form-core slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotF01FixedFormCore is the f01-fixed-form-core hook.
func slotF01FixedFormCore(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("f01-fixed-form-core")
}
