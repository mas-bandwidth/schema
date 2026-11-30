//go:build schema_leg_csharp2

// The csharp2 target's carry registration (docs/SPEC-TABLES.md §2): one call
// per target, beside its generator registration, extensible by per-slot
// carries_csharp2_<slot>.go files that add constructs with registerCarried.
package compiler

func init() {
	registerCarries("csharp2")
}
