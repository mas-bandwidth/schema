//go:build schema_leg_js2

package js2

import _ "embed"

// runtimeSource is the clean-room js2 runtime, emitted beside the generated
// .mjs modules so a generated file can `import ... from "./runtime.mjs"`. It is
// written once, here, and never varies with the unit.
//
//go:embed runtime.mjs
var runtimeSource string

// RuntimeSource returns the runtime's source bytes, for a driver that stages
// the generated output beside it.
func RuntimeSource() []byte {
	return []byte(runtimeSource)
}
