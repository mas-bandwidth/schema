//go:build schema_leg_fsharp

package compiler

// fsharpCarried is every construct the F# target carries (docs/SPEC-TABLES.md;
// docs/PORT-FSHARP.md, THE CARD MAP). It starts empty: the foundation carries
// no table construct. A later card that carries one adds a line in its OWN new
// file (compiler/carries_fsharp_<slot>.go, tag schema_leg_fsharp):
//
//	var _ = carryFsharp(carryTimestamp)
//
// Package-level variables initialise before any init() runs, so every such
// line has run when the init below registers the slice ONCE, and no later
// card edits this file.
var fsharpCarried []string

// carryFsharp adds a construct to fsharpCarried; its result exists only so the
// call can initialise a package-level blank variable.
func carryFsharp(construct string) bool {
	fsharpCarried = append(fsharpCarried, construct)
	return true
}

func init() {
	registerCarries("fsharp", fsharpCarried...)
}
