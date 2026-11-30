// Generator hook for p01-const-enum-flags.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_P01ConstEnumFlags.scala
var nativeP01ConstEnumFlags string

func emitP01ConstEnumFlags(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesP01ConstEnumFlags() []string { return nil }
