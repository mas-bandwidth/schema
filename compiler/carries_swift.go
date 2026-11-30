//go:build schema_leg_swift

package compiler

// swiftCarried is every construct the Swift target carries (docs/SPEC-TABLES.md;
// docs/PORT-SWIFT.md, THE CARD MAP). It starts empty: the skeleton carries no
// table construct. A later layer that carries one adds a line in its OWN new
// file (compiler/carries_swift_<surface>.go, tag schema_leg_swift):
//
//	var _ = carrySwift(carryForms)
//
// Package-level variables initialise before any init() runs, so every such
// line has run when the init below registers the slice ONCE, and no later
// layer edits this file.
var swiftCarried []string

// carrySwift adds a construct to swiftCarried; its result exists only so the
// call can initialise a package-level blank variable.
func carrySwift(construct string) bool {
	swiftCarried = append(swiftCarried, construct)
	return true
}

func init() {
	registerCarries("swift", swiftCarried...)
}
