// Generator hook for t17-table-defaults-renames.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_t17-table-defaults-renames.kt
var nativeT17TableDefaultsRenames string

func emitT17TableDefaultsRenames(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT17TableDefaultsRenames() []string { return nil }
