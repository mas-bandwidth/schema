// Generator hook for t18-table-widening-evolution.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_T18TableWideningEvolution.scala
var nativeT18TableWideningEvolution string

func emitT18TableWideningEvolution(unit *ir.Unit) (feature.Output, error) {
	return feature.Output{}, nil
}

func carriesT18TableWideningEvolution() []string { return nil }
