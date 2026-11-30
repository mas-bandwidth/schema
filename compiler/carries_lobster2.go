//go:build schema_leg_lobster2

package compiler

// registerCarries("lobster2") is the lobster2 target's carry registration
// (docs/SPEC-TABLES.md §2). A per-slot feature file —
// carries_lobster2_<slot>.go — adds a construct through [registerCarried] once
// that slot's codec lands, so this registration stays the one source of the
// target's identity.
func init() {
	registerCarries("lobster2")
}
