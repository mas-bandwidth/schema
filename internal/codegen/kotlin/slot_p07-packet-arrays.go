// Generator hook for p07-packet-arrays.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_p07-packet-arrays.kt
var nativeP07PacketArrays string

func emitP07PacketArrays(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesP07PacketArrays() []string { return nil }
