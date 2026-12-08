// Generator hook for p03-ranged-int.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_P03RangedInt.scala
var nativeP03RangedInt string

func emitP03RangedInt(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesP03RangedInt() []string { return nil }
