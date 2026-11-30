package lua2

import "fmt"

// slot is one feature slot of the lua2 target. Each slot is a self-contained,
// standalone feature (a packet, table, or fixed-form construct) that a later
// card fills in one at a time; at base every slot is pre-wired but
// unimplemented. A slot is one file: slot_<slot>.go here, runtime/slot_<slot>.lua
// for its runtime stub, and slot_<slot>_test.go for its oracle.
type slot struct {
	name string
}

// slots is every slot known to this build, in file-name (registration) order.
var slots []slot

// slotsByName indexes slots by name so slotState can refuse an unimplemented
// construct by name.
var slotsByName = map[string]slot{}

// registerSlot pre-wires one feature slot. It is called from each
// slot_<slot>.go file's init, so a slot is added as one file and the registry
// cannot silently collide. It panics on an empty or duplicate name.
func registerSlot(name string) {
	if name == "" {
		panic("lua2: cannot register an empty slot")
	}
	if _, exists := slotsByName[name]; exists {
		panic("lua2: slot already registered: " + name)
	}
	s := slot{name: name}
	slots = append(slots, s)
	slotsByName[name] = s
}

// slotState reports a slot's pre-wired state. At base every slot is
// unimplemented: it returns the slot's unimplemented error, so a construct a
// slot has not reached is refused loudly by name without blocking constructs
// other slots have already reached. It returns an unknown-slot error for a
// name no slot file registered.
func slotState(name string) error {
	if _, exists := slotsByName[name]; !exists {
		return fmt.Errorf("lua2: unknown slot %q", name)
	}
	return fmt.Errorf("unimplemented: lua2-%s", name)
}
