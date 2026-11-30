// Generator hook for t11-table-maps.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_T11TableMaps.scala
var nativeT11TableMaps string

func emitT11TableMaps(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT11TableMaps() []string { return nil }
