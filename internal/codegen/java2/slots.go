// The java2 slot registry. Every feature slot registers one emission hook here
// from its own slot_<slot>.go init; Generate walks the unit slot by slot and
// reaches each hook when it reaches that slot's constructs. A slot is pre-wired
// from the start: its hook returns UnimplementedSlot until the slot's claim
// lands, so an unlanded construct refuses cleanly and never blocks a sibling
// slot's constructs.
package java2

import "fmt"

// slotHook is the emission hook one slot registers. It returns nil once the
// slot's claim lands, or UnimplementedSlot while the slot is pre-wired.
type slotHook func() error

// slots is the registry, keyed by hyphenated slot name. Go runs a package's
// init functions in file-name order, so every slot_<slot>.go init runs before
// Generate is ever called.
var slots = map[string]slotHook{}

// registerSlot wires one slot's hook into the registry. A slot's slot_<slot>.go
// calls it from its own init. It panics on a duplicate, so a slot has exactly
// one registration.
func registerSlot(name string, hook slotHook) {
	if name == "" {
		panic("java2: cannot register an empty slot name")
	}
	if _, exists := slots[name]; exists {
		panic("java2: slot already registered: " + name)
	}
	slots[name] = hook
}

// UnimplementedSlot is the base error a pre-wired slot's hook returns until the
// slot lands its claim.
func UnimplementedSlot(name string) error {
	return fmt.Errorf("unimplemented: java2-%s", name)
}
