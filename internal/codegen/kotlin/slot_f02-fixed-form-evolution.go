// Generator hook for f02-fixed-form-evolution.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_f02-fixed-form-evolution.kt
var nativeF02FixedFormEvolution string

func emitF02FixedFormEvolution(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesF02FixedFormEvolution() []string { return nil }
