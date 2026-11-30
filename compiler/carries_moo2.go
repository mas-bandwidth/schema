//go:build schema_leg_moo2

// The moo2 carry registration (docs/SPEC-TABLES.md §11): one registration per
// target, in its own tagged file beside its generator registration. The
// foundation registers no gated construct; each per-slot
// carries_moo2_<slot>.go file adds one via registerCarried as its slot lands.
package compiler

func init() {
	registerCarries("moo2")
}
