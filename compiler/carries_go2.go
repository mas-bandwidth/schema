//go:build schema_leg_go2

package compiler

// The Go2 target's carry registration (docs/SPEC-TABLES.md §2): one call names
// the constructs this build's backend carries. Per-slot files named
// carries_go2_<slot>.go extend the set with registerCarried as each slot lands.
func init() {
	registerCarries("go2")
}
