// Generator hook for f05-reflection-descriptors.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_F05ReflectionDescriptors.scala
var nativeF05ReflectionDescriptors string

func emitF05ReflectionDescriptors(unit *ir.Unit) (feature.Output, error) {
	return feature.Output{}, nil
}

func carriesF05ReflectionDescriptors() []string { return nil }
