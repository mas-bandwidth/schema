// Package rust2 emits the rust2 target (see rust2.go). This file is the
// f05-reflection-descriptors slot's pre-wired emitter/carrier hook, registered in slots.go. It
// returns unimplemented until the slot lands.
package rust2

import "github.com/mas-bandwidth/schema/v3/ir"

// slotF05ReflectionDescriptors is the f05-reflection-descriptors hook.
func slotF05ReflectionDescriptors(_ *ir.Unit) (map[string][]byte, error) {
	return slotUnimplemented("f05-reflection-descriptors")
}
