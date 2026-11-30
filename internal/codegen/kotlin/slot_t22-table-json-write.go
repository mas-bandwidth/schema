// Generator hook for t22-table-json-write.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_t22-table-json-write.kt
var nativeT22TableJsonWrite string

func emitT22TableJsonWrite(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT22TableJsonWrite() []string { return nil }
