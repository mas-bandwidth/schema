// Generator hook for t16-table-64bit-id-vocab.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_t16-table-64bit-id-vocab.kt
var nativeT16Table64bitIdVocab string

func emitT16Table64bitIdVocab(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT16Table64bitIdVocab() []string { return nil }
