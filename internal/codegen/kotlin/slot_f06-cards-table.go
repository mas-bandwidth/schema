// Generator hook for f06-cards-table.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_f06-cards-table.kt
var nativeF06CardsTable string

func emitF06CardsTable(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesF06CardsTable() []string { return nil }
