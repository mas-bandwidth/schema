// Package rust2 emits the rust2 target (see rust2.go). This file is the
// p06-strings-bytes slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotP06StringsBytes is the p06-strings-bytes hook.
func slotP06StringsBytes(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("p06-strings-bytes")
}
