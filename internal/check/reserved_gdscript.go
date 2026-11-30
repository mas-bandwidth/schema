//go:build schema_leg_gdscript

// GDScript's row of the reserved-word table (SPEC §4.6), from its own file
// while the GDScript leg is behind the schema_leg_gdscript tag
// (docs/PORT-GDSCRIPT.md, NAMES): the compiler refuses to register a target
// with no row (compiler.requireReservedWords), and the row must not reach the
// untagged builds, where it would refuse schema names for every target before
// the port has joined the builtins. Joining moves this row into
// reservedLanguages in check.go and deletes this file.
//
// The words are Godot 4's GDScript keywords and literals, the built-in
// constants a bare identifier would shadow (PI, TAU, INF, NAN), and the
// lower-case built-in type names. A PascalCase engine name (a built-in type,
// a native class, a singleton) is not here: the emitter renames the class
// that would hide one (internal/codegen/gdscript/names.go), because refusing
// it here would refuse `Input` in every target's corpus.
package check

import (
	"sort"
	"strings"
)

const gdscriptReserved = `if elif else for while match when break continue pass return class
	class_name extends is in as self super signal func static const enum var
	breakpoint preload await yield assert void true false null not and or
	PI TAU INF NAN bool int float`

func init() {
	reservedLanguages = append(reservedLanguages, struct {
		lang    string
		targets []string
		words   string
	}{"GDScript", []string{"gdscript"}, gdscriptReserved})
	// targetReserved was built from the table before this init ran: add the
	// row's words to it the same way.
	for w := range strings.FieldsSeq(gdscriptReserved) {
		langs := targetReserved[w]
		found := false
		for _, l := range langs {
			if l == "GDScript" {
				found = true
			}
		}
		if !found {
			langs = append(langs, "GDScript")
			sort.Strings(langs)
			targetReserved[w] = langs
		}
	}
}
