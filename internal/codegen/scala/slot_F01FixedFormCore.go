// Generator hook for f01-fixed-form-core.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_F01FixedFormCore.scala
var nativeF01FixedFormCore string

func emitF01FixedFormCore(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesF01FixedFormCore() []string { return nil }
