//go:build schema_leg_js2

package js2

import (
	"embed"
	"strings"
)

// runtimeSource is the clean-room js2 runtime, emitted beside the generated
// .mjs modules so a generated file can `import ... from "./runtime.mjs"`. It is
// written once, here, and never varies with the unit.
//
//go:embed runtime.mjs
var runtimeSource string

// slotRuntime is the pre-wired per-slot runtime stubs, each a self-contained
// module body fragment. RuntimeSource appends them (in file-name order) so an
// emitted unit carries every slot's runtime surface before the slot's emitter
// lands; each stub is inert until its card fills it in.
//
//go:embed runtime/slot_*.mjs
var slotRuntime embed.FS

// RuntimeSource returns the runtime's source bytes, for a driver that stages
// the generated output beside it: the core runtime followed by every pre-wired
// slot stub, so the emitted unit is one self-contained runtime.mjs.
func RuntimeSource() []byte {
	var b strings.Builder
	b.WriteString(runtimeSource)
	entries, err := slotRuntime.ReadDir("runtime")
	if err != nil {
		panic(err)
	}
	for _, e := range entries {
		data, err := slotRuntime.ReadFile("runtime/" + e.Name())
		if err != nil {
			panic(err)
		}
		b.Write(data)
	}
	return []byte(b.String())
}
