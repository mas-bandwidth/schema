// Generator hook for t19-table-retain-unknown.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_t19-table-retain-unknown.kt
var nativeT19TableRetainUnknown string

func emitT19TableRetainUnknown(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT19TableRetainUnknown() []string { return nil }
