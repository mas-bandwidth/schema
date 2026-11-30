//go:build schema_leg_moo2

// The moo2 reserved-word row (SPEC §4.6). moo2 is moo's reserved words plus
// the two contextual keywords the fork's analyzer holds (continue, export,
// type, typeof), exactly as the moo row does; it is appended from its own
// tagged file so an untagged `go test ./internal/check` is untouched while a
// tagged `./compiler` satisfies requireReservedWords("moo2").
package check

import (
	"sort"
	"strings"
)

func init() {
	reservedLanguages = append(reservedLanguages, struct {
		lang    string
		targets []string
		words   string
	}{
		lang:    "Moo2",
		targets: []string{"moo2"},
		words:   "and break continue do else elseif end export false for function if in local nil not or repeat return then true type until while",
	})
	rebuildTargetReserved()
}

// rebuildTargetReserved rebuilds targetReserved from reservedLanguages after the
// moo2 row is appended, with each word's language list sorted — the same fold
// check.go performs at package initialization.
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
