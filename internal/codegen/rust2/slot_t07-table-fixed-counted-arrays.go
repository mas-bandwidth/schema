// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t07-table-fixed-counted-arrays slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT07TableFixedCountedArrays is the t07-table-fixed-counted-arrays hook.
func slotT07TableFixedCountedArrays(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t07-table-fixed-counted-arrays")
}
