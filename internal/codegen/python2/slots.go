// The python2 port's feature-slot registry. Each slot_<slot>.go file registers
// one pre-wired feature slot here; at the base of this card every slot's hook
// reports unimplemented, so unrelated constructs keep flowing through
// Generate unchanged.
package python2

import (
	"embed"
	"fmt"
	"io/fs"
	"sort"
)

// Slot is one pre-wired feature slot. A slot owns a single construct family of
// the python2 port; its Hook is the emitter/carrier entry point a later wave
// fills in. At base the hook returns an unimplemented error.
type Slot struct {
	Name string
	Hook func() error
}

var slotRegistry = map[string]Slot{}

// registerSlot adds one slot to the registry. It panics on an unnamed,
// duplicate, or hook-less registration so a missing hook is caught at init,
// not on first Generate.
func registerSlot(s Slot) {
	if s.Name == "" {
		panic("python2: cannot register an unnamed slot")
	}
	if s.Hook == nil {
		panic("python2: slot registered without a hook: " + s.Name)
	}
	if _, dup := slotRegistry[s.Name]; dup {
		panic("python2: slot already registered: " + s.Name)
	}
	slotRegistry[s.Name] = s
}

// unimplementedSlot is the base hook result: the slot is wired but not built.
func unimplementedSlot(name string) error {
	return fmt.Errorf("unimplemented: python2-%s", name)
}

// Slots returns every registered slot name in file-name order.
func Slots() []string {
	names := make([]string, 0, len(slotRegistry))
	for name := range slotRegistry {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

//go:embed runtime/slot_*.py
var slotRuntimeFS embed.FS

// slotRuntimeSources reads every embedded runtime stub into name -> source.
// The stubs ship in every emitted unit beside _schema_runtime.py.
func slotRuntimeSources() map[string][]byte {
	entries, err := fs.ReadDir(slotRuntimeFS, "runtime")
	if err != nil {
		panic("python2: cannot read embedded runtime stubs: " + err.Error())
	}
	out := make(map[string][]byte, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := fs.ReadFile(slotRuntimeFS, "runtime/"+e.Name())
		if err != nil {
			panic("python2: cannot read embedded runtime stub " + e.Name() + ": " + err.Error())
		}
		out[e.Name()] = data
	}
	return out
}
