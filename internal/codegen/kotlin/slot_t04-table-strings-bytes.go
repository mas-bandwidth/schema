// Generator hook for t04-table-strings-bytes.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_t04-table-strings-bytes.kt
var nativeT04TableStringsBytes string

func emitT04TableStringsBytes(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT04TableStringsBytes() []string { return nil }
