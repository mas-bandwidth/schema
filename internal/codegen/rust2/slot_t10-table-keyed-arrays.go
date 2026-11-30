// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t10-table-keyed-arrays slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT10TableKeyedArrays is the t10-table-keyed-arrays hook.
func slotT10TableKeyedArrays(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t10-table-keyed-arrays")
}
