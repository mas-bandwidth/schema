// Generator hook for t10-table-keyed-arrays.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_t10-table-keyed-arrays.kt
var nativeT10TableKeyedArrays string

func emitT10TableKeyedArrays(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT10TableKeyedArrays() []string { return nil }
