// Generator hook for f03-block-form.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_f03-block-form.kt
var nativeF03BlockForm string

func emitF03BlockForm(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesF03BlockForm() []string { return nil }
