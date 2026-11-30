//go:build schema_leg_goose2

// Carries registration for the goose2 t03-table-int128-fixed slot. At base the slot lifts
// no compiler carry gate: this file stays empty until the slot's construct
// lands and needs registerCarried("goose2", ...) (docs/SPEC-TABLES.md §2).
package compiler
