// Generator hook for f02-fixed-form-evolution.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_F02FixedFormEvolution.scala
var nativeF02FixedFormEvolution string

func emitF02FixedFormEvolution(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesF02FixedFormEvolution() []string { return nil }
