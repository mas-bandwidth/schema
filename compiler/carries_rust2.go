//go:build schema_leg_rust2

package compiler

// The rust2 target's carry registration (docs/SPEC-TABLES.md §2). A per-slot
// compiler/carries_rust2_<slot>.go file extends it with registerCarried, which
// runs after this file by file-name order (carries.go).
func init() {
	registerCarries("rust2")
}
