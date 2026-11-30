// Generator hook for p06-strings-bytes.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_p06-strings-bytes.kt
var nativeP06StringsBytes string

func emitP06StringsBytes(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesP06StringsBytes() []string { return nil }
