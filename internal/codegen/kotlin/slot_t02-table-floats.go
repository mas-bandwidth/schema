// Generator hook for t02-table-floats.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_t02-table-floats.kt
var nativeT02TableFloats string

func emitT02TableFloats(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT02TableFloats() []string { return nil }
