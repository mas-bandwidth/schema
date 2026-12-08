// Generator hook for t12-table-optionals.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_T12TableOptionals.scala
var nativeT12TableOptionals string

func emitT12TableOptionals(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT12TableOptionals() []string { return nil }
