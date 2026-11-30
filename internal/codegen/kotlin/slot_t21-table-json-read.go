// Generator hook for t21-table-json-read.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_t21-table-json-read.kt
var nativeT21TableJsonRead string

func emitT21TableJsonRead(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT21TableJsonRead() []string { return nil }
