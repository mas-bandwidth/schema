//go:build schema_leg_java2

// The java2 target's carry registration (docs/SPEC-TABLES.md §2, the carry*
// construct keys in carries.go): one registration per target, extensible by
// per-slot files named carries_java2_<slot>.go, whose init runs after this
// file's (Go runs a package's inits in file-name order).
package compiler

func init() {
	registerCarries("java2")
}
