//go:build schema_leg_js2

package compiler

// The js2 target's carry registration (docs/SPEC-TABLES.md §2): the target
// registers no tagged construct yet, so its entry is the empty set — one
// registration the per-slot compiler/carries_js2_<slot>.go files extend with
// registerCarried as each slot lands. The empty set is a real answer (js2 is
// present in this build), distinct from a build with no registration at all.
func init() {
	registerCarries("js2")
}
