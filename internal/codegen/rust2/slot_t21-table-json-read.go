// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t21-table-json-read slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT21TableJsonRead is the t21-table-json-read hook.
func slotT21TableJsonRead(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t21-table-json-read")
}
