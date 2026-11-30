//go:build schema_leg_csharp2

// The csharp2 target's row in the one reserved-word table (SPEC §4.6). It is
// a build-tagged file so that an untagged `go test ./internal/check` keeps the
// table exactly as it ships, while a build with -tags schema_leg_csharp2 adds
// the row the compiler's registration demands (compiler.requireReservedWords).
package check

import (
	"sort"
	"strings"
)

// The csharp2 reserved words are the C# keywords and literals, held as a
// distinct row so the checker refuses a schema name in them whatever target is
// generated (SPEC §4.6: "generated output never puts out keywords in Y").
const csharp2Words = "abstract as base bool break byte case catch char checked class const continue decimal default delegate do double else enum event explicit extern false finally fixed float for foreach goto if implicit in int interface internal is lock long namespace new null object operator out override params private protected public readonly ref return sbyte sealed short sizeof stackalloc static string struct switch this throw true try typeof uint ulong unchecked unsafe ushort using virtual void volatile while"

func init() {
	reservedLanguages = append(reservedLanguages, struct {
		lang    string
		targets []string
		words   string
	}{"Csharp2", []string{"csharp2"}, csharp2Words})
	rebuildTargetReserved()
}

// rebuildTargetReserved recomputes targetReserved from reservedLanguages, the
// same projection check.go builds at package-init: each word mapped to the
// SORTED list of languages that reserve it. The init above appends a row, so
// the map must be rebuilt with it.
func rebuildTargetReserved() {
	m := map[string]map[string]bool{}
	for _, row := range reservedLanguages {
		for w := range strings.FieldsSeq(row.words) {
			if m[w] == nil {
				m[w] = map[string]bool{}
			}
			m[w][row.lang] = true
		}
	}
	out := map[string][]string{}
	for w, langs := range m {
		l := make([]string, 0, len(langs))
		for lang := range langs {
			l = append(l, lang)
		}
		sort.Strings(l)
		out[w] = l
	}
	targetReserved = out
}
