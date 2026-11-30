// Package rust2 emits the rust2 target (see rust2.go). This file is the
// f03-block-form slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotF03BlockForm is the f03-block-form hook.
func slotF03BlockForm(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("f03-block-form")
}
