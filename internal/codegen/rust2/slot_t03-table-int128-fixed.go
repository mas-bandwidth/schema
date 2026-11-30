// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t03-table-int128-fixed slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT03TableInt128Fixed is the t03-table-int128-fixed hook.
func slotT03TableInt128Fixed(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t03-table-int128-fixed")
}
