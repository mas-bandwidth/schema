//go:build schema_leg_haxe

// Haxe's row of the reserved-word table (SPEC §4.6), from its own file while
// the Haxe leg is behind the schema_leg_haxe tag (docs/PORT-HAXE.md, NAMES):
// the compiler refuses to register a target with no row
// (compiler.requireReservedWords), and the row must not reach the untagged
// builds, where it would refuse schema names for every target before the
// port has joined the builtins. Joining moves this row into
// reservedLanguages in check.go and deletes this file.
//
// The words are Haxe 4's keywords. The emitter spells members PascalCase
// (ir.GoExportName), so no member meets one; a package component, an enum
// variant or a union arm still could, and internal/codegen/haxe/names.go
// refuses those by name too.
package check

import (
	"sort"
	"strings"
)

const haxeReserved = `abstract break case cast catch class continue default do dynamic else enum
	extends extern false final for function if implements import in inline interface macro new null
	operator overload override package private public return static super switch this throw true try
	typedef untyped using var while`

func init() {
	reservedLanguages = append(reservedLanguages, struct {
		lang    string
		targets []string
		words   string
	}{"Haxe", []string{"haxe"}, haxeReserved})
	// targetReserved was built from the table before this init ran: add the
	// row's words to it the same way.
	for w := range strings.FieldsSeq(haxeReserved) {
		langs := targetReserved[w]
		found := false
		for _, l := range langs {
			if l == "Haxe" {
				found = true
			}
		}
		if !found {
			langs = append(langs, "Haxe")
			sort.Strings(langs)
			targetReserved[w] = langs
		}
	}
}
