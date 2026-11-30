// Generator hook for t18-table-widening-evolution.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_T18TableWideningEvolution.kt
var nativeT18TableWideningEvolution string

func emitT18TableWideningEvolution(unit *ir.Unit) (feature.Output, error) {
	return feature.Output{}, nil
}

func carriesT18TableWideningEvolution() []string { return nil }
