// Generator hook for t06-table-by-value-pointers.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_t06-table-by-value-pointers.kt
var nativeT06TableByValuePointers string

func emitT06TableByValuePointers(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT06TableByValuePointers() []string { return nil }
