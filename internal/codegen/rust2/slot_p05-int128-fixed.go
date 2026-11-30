// Package rust2 emits the rust2 target (see rust2.go). This file is the
// p05-int128-fixed slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotP05Int128Fixed is the p05-int128-fixed hook.
func slotP05Int128Fixed(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("p05-int128-fixed")
}
