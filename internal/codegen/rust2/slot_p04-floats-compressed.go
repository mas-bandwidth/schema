// Package rust2 emits the rust2 target (see rust2.go). This file is the
// p04-floats-compressed slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotP04FloatsCompressed is the p04-floats-compressed hook.
func slotP04FloatsCompressed(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("p04-floats-compressed")
}
