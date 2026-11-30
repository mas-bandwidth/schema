//go:build schema_leg_haxe

package compiler

// haxeCarried is every construct the Haxe target carries (docs/SPEC-TABLES.md;
// docs/PORT-HAXE.md, THE CARDS). It starts empty: the foundation carries no
// gated table construct. A card that carries one adds a line in its OWN file
// (compiler/carries_haxe_<slot>.go):
//
//	var _ = carryHaxe(carryForms)
//
// Package-level variables initialise before any init() runs, so every such
// line has run when the init below registers the slice ONCE.
var haxeCarried []string

// carryHaxe adds a construct to haxeCarried; its result exists only so the
// call can initialise a package-level blank variable.
func carryHaxe(construct string) bool {
	haxeCarried = append(haxeCarried, construct)
	return true
}

func init() {
	registerCarries("haxe", haxeCarried...)
}
