// Generator hook for p02-int-bits.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_p02-int-bits.kt
var nativeP02IntBits string

func emitP02IntBits(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesP02IntBits() []string { return nil }
