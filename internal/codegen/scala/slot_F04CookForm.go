// Generator hook for f04-cook-form.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_F04CookForm.scala
var nativeF04CookForm string

func emitF04CookForm(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesF04CookForm() []string { return nil }
