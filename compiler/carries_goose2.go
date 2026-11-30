//go:build schema_leg_goose2

package compiler

// The goose2 target's carry registration. The per-slot files
// carries_goose2_<slot>.go extend it with registerCarried("goose2", ...) as
// each construct lands (docs/SPEC-TABLES.md §2); Go runs init functions in
// file-name order, so this registration runs before the per-slot ones.
func init() {
	registerCarries("goose2")
}
