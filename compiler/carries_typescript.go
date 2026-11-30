//go:build schema_leg_typescript

// The TypeScript target's carried constructs (docs/SPEC-TABLES.md;
// docs/PORT-RUBY.md, THE CARD MAP). It starts empty: the foundation carries no
// gated construct. registerCarries("typescript", ...) is deferred until
// TypeScript's reserved words land in internal/check (SPEC §4.6) — the same
// row registerBuiltin requires — so this file is the placeholder that becomes
// the registration when the row lands. The keyword escaping itself already
// lives in internal/codegen/typescript/names.go.
package compiler
