// Package rust2 emits the rust2 target (see rust2.go). This file is the
// f06-cards-table slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotF06CardsTable is the f06-cards-table hook.
func slotF06CardsTable(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("f06-cards-table")
}
