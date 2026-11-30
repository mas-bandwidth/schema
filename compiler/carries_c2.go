//go:build schema_leg_c2

// The c2 target's carry registration (docs/SPEC-TABLES.md §2). The foundation
// card registers c2 carrying no gated constructs yet; per-slot
// carries_c2_<slot>.go files call registerCarried("c2", ...) as each slot
// lands, and their file names sort after this one so they run later.
package compiler

func init() {
	registerCarries("c2")
}
