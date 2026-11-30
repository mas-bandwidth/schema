// Generator hook for t22-table-json-write.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_T22TableJsonWrite.scala
var nativeT22TableJsonWrite string

func emitT22TableJsonWrite(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT22TableJsonWrite() []string { return nil }
