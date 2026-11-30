//go:build schema_leg_cpp2

package compiler

// The cpp2 target registers its carried constructs here (docs/SPEC-TABLES.md
// §2); the empty registration names it a live table backend that carries none
// of the gated constructs yet, so per-slot compiler/carries_cpp2_<slot>.go
// files can add constructs with registerCarried as slots land.
func init() {
	registerCarries("cpp2")
}
