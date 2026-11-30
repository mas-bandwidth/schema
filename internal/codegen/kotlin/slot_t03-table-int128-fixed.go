// Generator hook for t03-table-int128-fixed.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_t03-table-int128-fixed.kt
var nativeT03TableInt128Fixed string

func emitT03TableInt128Fixed(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT03TableInt128Fixed() []string { return nil }
