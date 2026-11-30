// Generator hook for p04-floats-compressed.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_p04-floats-compressed.kt
var nativeP04FloatsCompressed string

func emitP04FloatsCompressed(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesP04FloatsCompressed() []string { return nil }
