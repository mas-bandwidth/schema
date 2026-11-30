// Generator hook for p02-int-bits.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_P02IntBits.scala
var nativeP02IntBits string

func emitP02IntBits(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesP02IntBits() []string { return nil }
