// Generator hook for t02-table-floats.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_T02TableFloats.scala
var nativeT02TableFloats string

func emitT02TableFloats(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT02TableFloats() []string { return nil }
