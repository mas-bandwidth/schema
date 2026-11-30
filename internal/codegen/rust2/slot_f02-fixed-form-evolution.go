// Package rust2 emits the rust2 target (see rust2.go). This file is the
// f02-fixed-form-evolution slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotF02FixedFormEvolution is the f02-fixed-form-evolution hook.
func slotF02FixedFormEvolution(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("f02-fixed-form-evolution")
}
