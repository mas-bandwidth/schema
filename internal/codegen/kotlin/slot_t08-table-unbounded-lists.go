// Generator hook for t08-table-unbounded-lists.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_t08-table-unbounded-lists.kt
var nativeT08TableUnboundedLists string

func emitT08TableUnboundedLists(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT08TableUnboundedLists() []string { return nil }
