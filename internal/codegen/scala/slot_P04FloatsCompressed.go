// Generator hook for p04-floats-compressed.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_P04FloatsCompressed.scala
var nativeP04FloatsCompressed string

func emitP04FloatsCompressed(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesP04FloatsCompressed() []string { return nil }
