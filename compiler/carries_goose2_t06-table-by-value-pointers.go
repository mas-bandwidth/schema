//go:build schema_leg_goose2

// Carries registration for the goose2 t06-table-by-value-pointers slot. At base the slot lifts
// no compiler carry gate: this file stays empty until the slot's construct
// lands and needs registerCarried("goose2", ...) (docs/SPEC-TABLES.md §2).
package compiler
