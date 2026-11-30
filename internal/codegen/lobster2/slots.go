//go:build schema_leg_lobster2

package lobster2

import "fmt"

// slotHooks is the registry of pre-wired feature-slot hooks. Each
// slot_<slot>.go file registers its slot here from an init function; the hook
// is the single place that slot's emitter/carrier code lands once its codec is
// implemented. At base every hook returns slotUnimplemented(<slot>).
var slotHooks = map[string]func() error{}

// registerSlot records a slot's pre-wired hook. It panics on a duplicate so a
// slot registers exactly once, keeping each slot disjoint and standalone.
func registerSlot(slot string, hook func() error) {
	if _, exists := slotHooks[slot]; exists {
		panic("lobster2: slot " + slot + " registered twice")
	}
	slotHooks[slot] = hook
}

// slotUnimplemented is the base result every pre-wired slot hook returns until
// its codec lands: it names the slot and nothing else, so the emitter refuses
// exactly the construct the slot names and no unrelated construct.
func slotUnimplemented(slot string) error {
	return fmt.Errorf("unimplemented: lobster2-%s", slot)
}
