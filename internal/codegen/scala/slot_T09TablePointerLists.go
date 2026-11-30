// Generator hook for t09-table-pointer-lists.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_T09TablePointerLists.scala
var nativeT09TablePointerLists string

func emitT09TablePointerLists(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT09TablePointerLists() []string { return nil }
