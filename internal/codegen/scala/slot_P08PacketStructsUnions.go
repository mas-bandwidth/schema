// Generator hook for p08-packet-structs-unions.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_P08PacketStructsUnions.scala
var nativeP08PacketStructsUnions string

func emitP08PacketStructsUnions(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesP08PacketStructsUnions() []string { return nil }
