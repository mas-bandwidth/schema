package moo2

import "fmt"

// slots holds every standalone feature slot's pre-wired emitter/carrier hook,
// keyed by slot name. The foundation lands first; each later slot card fills
// in its slot's hook, so at base every hook returns an unimplemented error and
// blocks no unrelated construct. Each slot_<slot>.go file registers one entry.
var slots = map[string]func() error{}

// registerSlot records one slot's pre-wired hook. Go runs a package's init
// functions in file-name order, so slots.go's package-level map literal is
// already live before any slot_<slot>.go file's init calls this.
func registerSlot(name string, hook func() error) {
	if _, ok := slots[name]; ok {
		panic("moo2: slot registered twice: " + name)
	}
	slots[name] = hook
}

// unimplementedSlot is the base verdict every slot hook returns: the slot is
// pre-wired and refused by name until its card lands.
func unimplementedSlot(name string) error {
	return fmt.Errorf("moo2: slot %s is not implemented at base", name)
}
