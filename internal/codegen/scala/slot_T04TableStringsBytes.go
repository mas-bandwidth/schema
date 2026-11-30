// Generator hook for t04-table-strings-bytes.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_T04TableStringsBytes.scala
var nativeT04TableStringsBytes string

func emitT04TableStringsBytes(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT04TableStringsBytes() []string { return nil }
