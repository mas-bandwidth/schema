// Package slot owns the kotlin generator feature t07-table-fixed-counted-arrays.
package slot

import (
	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

// Emit returns no contribution for a unit outside this feature's coverage.
func Emit(u *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

// Carries names centrally gated compiler constructs implemented by this slot.
func Carries() []string { return nil }
