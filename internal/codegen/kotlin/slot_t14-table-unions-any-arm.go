// Generator hook for t14-table-unions-any-arm.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_t14-table-unions-any-arm.kt
var nativeT14TableUnionsAnyArm string

func emitT14TableUnionsAnyArm(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT14TableUnionsAnyArm() []string { return nil }
