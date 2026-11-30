// Generator hook for t21-table-json-read.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_T21TableJsonRead.scala
var nativeT21TableJsonRead string

func emitT21TableJsonRead(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT21TableJsonRead() []string { return nil }
