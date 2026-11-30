//go:build schema_leg_js2

package check

import (
	"sort"
	"strings"
)

// js2ReservedWords are the reserved words of the js2 target (SPEC §4.6): the
// JavaScript keyword and literal set, plus the predeclared `undefined` a
// generated top-level name would shadow. The js2 row is gated behind the
// schema_leg_js2 build tag so an untagged `go test ./internal/check` sees the
// same table it always has, while a tagged `./compiler` satisfies
// compiler.requireReservedWords("js2") when the js2 target registers.
const js2ReservedWords = "await break case catch class const continue debugger default delete do else enum export extends false finally for function if implements import in instanceof interface let new null package private protected public return static super switch this throw true try typeof undefined var void while with yield"

func init() {
	reservedLanguages = append(reservedLanguages, struct {
		lang    string
		targets []string
		words   string
	}{"Js2", []string{"js2"}, js2ReservedWords})

	for _, w := range strings.Fields(js2ReservedWords) {
		langs := targetReserved[w]
		if !containsLang(langs, "Js2") {
			langs = append(langs, "Js2")
			sort.Strings(langs)
			targetReserved[w] = langs
		}
	}
}

// containsLang reports whether langs already holds lang, kept sorted by the
// caller so the reserved-word table stays the one the diagnostics print.
func containsLang(langs []string, lang string) bool {
	for _, l := range langs {
		if l == lang {
			return true
		}
	}
	return false
}
