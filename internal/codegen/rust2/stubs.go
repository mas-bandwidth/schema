// Package rust2 emits the rust2 target (see rust2.go). This file embeds the
// runtime slot stubs — one disjoint, standalone runtime/slot_<slot>.rs file
// per slot — so they travel with the compiled emitter and are compiled beside
// the runtime by the foundation oracle (foundation_test.go).
package rust2

import (
	"embed"
	"sort"
)

// runtimeStubFS embeds every runtime slot stub, keyed by its path under the
// emitted unit (runtime/slot_<slot>.rs).
//
//go:embed runtime/*.rs
var runtimeStubFS embed.FS

// runtimeStub returns one slot's runtime stub source.
func runtimeStub(name string) ([]byte, error) {
	return runtimeStubFS.ReadFile("runtime/slot_" + name + ".rs")
}

// runtimeStubPaths lists the embedded runtime stub paths in lexical order.
func runtimeStubPaths() []string {
	entries, err := runtimeStubFS.ReadDir("runtime")
	if err != nil {
		panic(err)
	}
	paths := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			paths = append(paths, "runtime/"+e.Name())
		}
	}
	sort.Strings(paths)
	return paths
}
