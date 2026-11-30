// Generator hook for t03-table-int128-fixed.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_T03TableInt128Fixed.scala
var nativeT03TableInt128Fixed string

func emitT03TableInt128Fixed(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT03TableInt128Fixed() []string { return nil }
