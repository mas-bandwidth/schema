// Generator hook for t15-table-packet-types.
package kotlin

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_t15-table-packet-types.kt
var nativeT15TablePacketTypes string

func emitT15TablePacketTypes(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT15TablePacketTypes() []string { return nil }
