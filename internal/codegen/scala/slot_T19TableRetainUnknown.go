// Generator hook for t19-table-retain-unknown.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_T19TableRetainUnknown.scala
var nativeT19TableRetainUnknown string

func emitT19TableRetainUnknown(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT19TableRetainUnknown() []string { return nil }
