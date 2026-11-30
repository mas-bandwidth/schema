// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t04-table-strings-bytes slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT04TableStringsBytes is the t04-table-strings-bytes hook.
func slotT04TableStringsBytes(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t04-table-strings-bytes")
}
