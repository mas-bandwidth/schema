// Generator hook for t05-table-blobs.
package scala

import (
	_ "embed"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/scala/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime/slot_T05TableBlobs.scala
var nativeT05TableBlobs string

func emitT05TableBlobs(unit *ir.Unit) (feature.Output, error) { return feature.Output{}, nil }

func carriesT05TableBlobs() []string { return nil }
