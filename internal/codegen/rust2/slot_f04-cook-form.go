// Package rust2 emits the rust2 target (see rust2.go). This file is the
// f04-cook-form slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotF04CookForm is the f04-cook-form hook.
func slotF04CookForm(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("f04-cook-form")
}
