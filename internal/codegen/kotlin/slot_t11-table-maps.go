// Generator hook for t11-table-maps.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_t11-table-maps.kt
var nativeT11TableMaps string

func emitT11TableMaps(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT11TableMaps() []string { return nil }
