//go:build schema_leg_lua2

// The lua2 target's carry registration (docs/SPEC-TABLES.md §2). The base
// slot registers the target's identity here, with no constructs yet; each
// later slot adds a construct through a carries_lua2_<slot>.go file beside
// this one, whose init runs after this one in file-name order.
package compiler

func init() {
	registerCarries("lua2")
}
