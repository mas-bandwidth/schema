// The csharp2 emitter's feature-slot registry. Every feature the foundation
// does not carry owns one hyphenated slot (p01-const-enum-flags, ...). A slot
// card registers its hook in its own slot_<slot>.go file; at this base every
// hook returns [unimplemented], so a construct the slot owns refuses by name
// while constructs no slot owns keep running through the foundation emitter.
package csharp2

import (
	"fmt"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// slots is the registry of every csharp2 feature slot, keyed by the slot's
// hyphenated name. Each slot_<slot>.go file adds one entry from its init.
var slots = map[string]func(*ir.Unit) error{}

// registerSlot records slot name's emitter/carrier hook. It panics on an empty
// name or a duplicate registration so a slot card cannot silently overwrite
// another slot's hook.
func registerSlot(name string, hook func(*ir.Unit) error) {
	if name == "" {
		panic("csharp2: cannot register a slot with an empty name")
	}
	if _, exists := slots[name]; exists {
		panic("csharp2: slot already registered: " + name)
	}
	slots[name] = hook
}

// unimplemented is the error every base slot hook returns: it refuses the
// slot's construct by name without disturbing anything else.
func unimplemented(name string) error {
	return fmt.Errorf("unimplemented: csharp2-%s", name)
}
