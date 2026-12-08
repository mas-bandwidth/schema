// Generator hook for t01-table-scalars.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_T01TableScalars.scala
var nativeT01TableScalars string

func emitT01TableScalars(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT01TableScalars() []string { return nil }
