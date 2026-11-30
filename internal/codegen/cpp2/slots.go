// The cpp2 slot registry (docs/PORT-CPP2.md, "THE SLOTS"): one pre-wired
// emitter/carrier hook per feature slot. Each slot's own slot_<slot>.go file
// registers its hook here; at foundation every hook returns unimplementedSlot,
// so a slot refuses its construct by name rather than emitting a second wire.
package cpp2

import "fmt"

// slotHook is the emitter/carrier hook one feature slot registers. It returns
// a non-nil error naming the slot while the slot is unimplemented; the slot's
// card replaces the hook body with its real emission.
type slotHook func() error

// slotHooks is the cpp2 slot registry: slot name -> hook. The 36 disjoint
// slot files register exactly once each; registerSlot panics on a duplicate.
var slotHooks = map[string]slotHook{}

// registerSlot records a slot's hook. It panics on an empty name or a
// duplicate, keeping the 36 disjoint slot files disjoint.
func registerSlot(name string, hook slotHook) {
	if name == "" {
		panic("cpp2: cannot register an empty slot")
	}
	if _, exists := slotHooks[name]; exists {
		panic("cpp2: slot already registered: " + name)
	}
	slotHooks[name] = hook
}

// unimplementedSlot is the base hook body a slot registers until its card
// lands: it returns the slot's named refusal, so the emitter blocks that
// construct by name without blocking any other construct.
func unimplementedSlot(name string) slotHook {
	return func() error {
		return fmt.Errorf("cpp2: slot %s is unimplemented (docs/PORT-CPP2.md, THE SLOTS)", name)
	}
}
