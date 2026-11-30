//go:build schema_leg_fsharp

// The F# target through the compiler's driver (docs/PORT-FSHARP.md), in a build
// with the schema_leg_fsharp tag:
// `go test -tags schema_leg_fsharp ./compiler -run FSharp`.
package compiler

import (
	"slices"
	"testing"
)

// TestFSharpTargetRegistered: the tagged build carries the fsharp target,
// registered from its own init, with its table carries set registered empty.
func TestFSharpTargetRegistered(t *testing.T) {
	t.Parallel()
	if !slices.Contains(New().Targets(), "fsharp") {
		t.Fatalf("the schema_leg_fsharp build lists no fsharp target: %v", New().Targets())
	}
	if got, ok := Carried("fsharp"); !ok || len(got) != 0 {
		t.Fatalf("the fsharp target registered no empty carries set: %v, %v", got, ok)
	}
}
