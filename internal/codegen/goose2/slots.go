// The goose2 slot registry: the 36 disjoint, standalone feature slots of the
// port (docs/PORT-GOOSE2.md, "THE SLOTS"). Each slot ships four artifacts —
// generator (slot_<slot>.go), runtime stub (runtime/slot_<slot>.goose), test
// (slot_<slot>_test.go) and carries registration (compiler/carries_goose2_<slot>.go)
// — and its generator registers it here from its init. The emitter reads this
// registry to decide whether a construct is carried or still refused by name,
// so an unimplemented slot never blocks a construct another slot carries.
package goose2

// SlotStatus is a slot's implementation state.
type SlotStatus int

const (
	// SlotUnimplemented is a slot whose generator has not landed: the emitter
	// refuses the constructs that slot owns, by name.
	SlotUnimplemented SlotStatus = iota
	// SlotImplemented is a slot whose generator, runtime, test and carries
	// registration are all wired.
	SlotImplemented
)

// slots is the registry, keyed by a slot's hyphenated digest name.
var slots = map[string]SlotStatus{}

// slotOrder records registration order (Go runs package init functions in
// file-name order, so this is the slots' lexical order).
var slotOrder []string

// registerSlot registers one slot at its base status, SlotUnimplemented. It
// panics on a duplicate, so two generator files can never claim one slot.
func registerSlot(name string) {
	if _, exists := slots[name]; exists {
		panic("goose2: slot already registered: " + name)
	}
	slots[name] = SlotUnimplemented
	slotOrder = append(slotOrder, name)
}

// SlotStatusOf reports a slot's implementation status. An unregistered name
// reads as SlotUnimplemented, so a construct never blocks on a slot this build
// does not register.
func SlotStatusOf(name string) SlotStatus {
	return slots[name]
}

// SlotNames returns the registered slots in registration order.
func SlotNames() []string {
	return append([]string(nil), slotOrder...)
}
