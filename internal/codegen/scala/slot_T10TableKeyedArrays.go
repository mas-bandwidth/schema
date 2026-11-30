// Generator hook for t10-table-keyed-arrays.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_T10TableKeyedArrays.scala
var nativeT10TableKeyedArrays string

func emitT10TableKeyedArrays(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT10TableKeyedArrays() []string { return nil }
