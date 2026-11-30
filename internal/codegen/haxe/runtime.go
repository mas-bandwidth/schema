package haxe

import (
	"embed"
	"io/fs"
	"path"
)

// runtimeFS is the Haxe runtime, every file of runtime/schemahx by glob: a
// card that adds a runtime class adds one file there and edits nothing
// (docs/PORT-HAXE.md, THE RUNTIME LAYOUT).
//
//go:embed runtime/schemahx/*.hx runtime/slot_*.hx
var runtimeFS embed.FS

// Runtime is the runtime as generated output: schemahx/<Name>.hx -> bytes,
// emitted verbatim beside the unit's package directory.
func Runtime() map[string][]byte {
	out := map[string][]byte{}
	entries, err := fs.Glob(runtimeFS, "runtime/schemahx/*.hx")
	if err != nil {
		panic(err) // the pattern is a constant
	}
	for _, name := range entries {
		data, err := runtimeFS.ReadFile(name)
		if err != nil {
			panic(err) // embedded
		}
		out[RuntimePackage+"/"+path.Base(name)] = data
	}
	// every slot's runtime, runtime/slot_<id>.hx, is the class Slot<Pascal>
	// (a Haxe module name cannot hold a hyphen)
	for _, id := range SlotIDs() {
		data, err := runtimeFS.ReadFile("runtime/slot_" + id + ".hx")
		if err != nil {
			panic(err) // every slot's stub is in the tree
		}
		out[RuntimePackage+"/Slot"+SlotPascal(id)+".hx"] = data
	}
	return out
}
