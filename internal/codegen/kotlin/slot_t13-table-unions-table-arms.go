// Generator hook for t13-table-unions-table-arms.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_t13-table-unions-table-arms.kt
var nativeT13TableUnionsTableArms string

func emitT13TableUnionsTableArms(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT13TableUnionsTableArms() []string { return nil }
