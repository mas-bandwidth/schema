// Generator hook for p05-int128-fixed.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_P05Int128Fixed.scala
var nativeP05Int128Fixed string

func emitP05Int128Fixed(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesP05Int128Fixed() []string { return nil }
