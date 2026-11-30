// Generator hook for p03-ranged-int.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_p03-ranged-int.kt
var nativeP03RangedInt string

func emitP03RangedInt(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesP03RangedInt() []string { return nil }
