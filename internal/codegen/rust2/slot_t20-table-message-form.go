// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t20-table-message-form slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT20TableMessageForm is the t20-table-message-form hook.
func slotT20TableMessageForm(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t20-table-message-form")
}
