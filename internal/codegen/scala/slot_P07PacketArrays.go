// Generator hook for p07-packet-arrays.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_P07PacketArrays.scala
var nativeP07PacketArrays string

func emitP07PacketArrays(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesP07PacketArrays() []string { return nil }
