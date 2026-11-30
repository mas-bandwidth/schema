// Generator hook for f05-reflection-descriptors.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_f05-reflection-descriptors.kt
var nativeF05ReflectionDescriptors string

func emitF05ReflectionDescriptors(unit *ir.Unit) (feature.Output, error) {
	return feature.Output{}, nil
}

func carriesF05ReflectionDescriptors() []string { return nil }
