// Generator hook for t07-table-fixed-counted-arrays.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_t07-table-fixed-counted-arrays.kt
var nativeT07TableFixedCountedArrays string

func emitT07TableFixedCountedArrays(unit *ir.Unit) (feature.Output, error) {
	return feature.Output{}, nil
}

func carriesT07TableFixedCountedArrays() []string { return nil }
