// Package rust2 emits the rust2 target (see rust2.go). This file is the
// t05-table-blobs slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotT05TableBlobs is the t05-table-blobs hook.
func slotT05TableBlobs(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("t05-table-blobs")
}
