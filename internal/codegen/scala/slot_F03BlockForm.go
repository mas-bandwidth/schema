// Generator hook for f03-block-form.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_F03BlockForm.scala
var nativeF03BlockForm string

func emitF03BlockForm(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesF03BlockForm() []string { return nil }
