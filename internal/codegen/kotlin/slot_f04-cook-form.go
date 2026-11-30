// Generator hook for f04-cook-form.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_f04-cook-form.kt
var nativeF04CookForm string

func emitF04CookForm(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesF04CookForm() []string { return nil }
