// Generator hook for t07-table-fixed-counted-arrays.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_T07TableFixedCountedArrays.scala
var nativeT07TableFixedCountedArrays string

func emitT07TableFixedCountedArrays(unit *ir.Unit) (feature.Output, error) {
	return feature.Output{}, nil
}

func carriesT07TableFixedCountedArrays() []string { return nil }
