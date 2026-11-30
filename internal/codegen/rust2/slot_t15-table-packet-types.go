// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t15-table-packet-types slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT15TablePacketTypes is the t15-table-packet-types hook.
func slotT15TablePacketTypes(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t15-table-packet-types")
}
