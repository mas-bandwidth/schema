// Generator hook for f06-cards-table.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_F06CardsTable.scala
var nativeF06CardsTable string

func emitF06CardsTable(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesF06CardsTable() []string { return nil }
