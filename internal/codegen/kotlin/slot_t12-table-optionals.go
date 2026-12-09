// Generator hook for t12-table-optionals.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_t12-table-optionals.kt
var nativeT12TableOptionals string

func emitT12TableOptionals(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT12TableOptionals() []string { return nil }
