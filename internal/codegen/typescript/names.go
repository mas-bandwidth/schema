// Package typescript emits the TypeScript target: one .ts module per schema
// file — Constants.schema -> Constants.ts — deterministic to the byte
// (SPEC §6.1), plus the runtime under runtime/ emitted beside them.
//
// This is a FOUNDATION backend: the packet surface carries bool, bits(N),
// bare uint8..uint64, const, reserved and align in a straight-line
// write/read, and the table surface carries Form-1 / Form-3 shells over bool
// and bare scalar slots. A construct this foundation does not carry is
// refused by name rather than emitted wrong.
//
// TypeScript keyword escaping lives in names.go, not in internal/check:
// until the port joins the builtins the checker knows no TypeScript row, so
// the emitter is the one place a reserved word is made a safe identifier.
package typescript

import "github.com/mas-bandwidth/schema/v3/ir"

// tsReserved is TypeScript's reserved words and literals, plus the two
// identifiers a generated class must not shadow (constructor, prototype).
// A schema identifier that spells one takes a trailing underscore, the same
// treatment a Go table takes for a Go word (SPEC.md §4.6): `class` -> class_.
var tsReserved = map[string]bool{
	"break": true, "case": true, "catch": true, "class": true, "const": true,
	"continue": true, "debugger": true, "default": true, "delete": true, "do": true,
	"else": true, "enum": true, "export": true, "extends": true, "false": true,
	"finally": true, "for": true, "function": true, "if": true, "import": true,
	"in": true, "instanceof": true, "new": true, "null": true, "return": true,
	"super": true, "switch": true, "this": true, "throw": true, "true": true,
	"try": true, "typeof": true, "var": true, "void": true, "while": true,
	"with": true, "as": true, "implements": true, "interface": true, "let": true,
	"package": true, "private": true, "protected": true, "public": true,
	"static": true, "yield": true, "any": true, "boolean": true, "constructor": true,
	"declare": true, "get": true, "module": true, "require": true, "number": true,
	"set": true, "string": true, "symbol": true, "type": true, "from": true,
	"of": true, "await": true, "async": true, "namespace": true, "abstract": true,
	"readonly": true, "keyof": true, "unique": true, "unknown": true, "never": true,
	"undefined": true, "bigint": true, "object": true,
}

// memberName is the one mapping from a schema field name to its TypeScript
// storage member: lower_snake_case -> lowerCamelCase (ir.DartMemberName), then
// a reserved word escapes with a trailing underscore. The one-to-one lowering
// matches the Go checker's collision surface, so two fields collide here only
// where they collide in Go.
func memberName(name string) string {
	return escapeIdentifier(ir.DartMemberName(name))
}

// declName is a declaration's TypeScript identifier: the schema spelling, and
// a reserved word escapes with a trailing underscore. Schema type, enum and
// union names are already UpperCamelCase.
func declName(name string) string {
	return escapeIdentifier(name)
}

// escapeIdentifier appends a trailing underscore to a TypeScript reserved word
// and leaves every other identifier alone.
func escapeIdentifier(name string) string {
	if tsReserved[name] {
		return name + "_"
	}
	return name
}
