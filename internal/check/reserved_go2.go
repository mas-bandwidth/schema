//go:build schema_leg_go2

package check

import (
	"sort"
	"strings"
)

// init adds the Go2 row to the one reserved-word table (SPEC §4.6) and rebuilds
// targetReserved so the checker refuses a schema name that spells a Go2 word,
// whatever target is generated. The row lives in this file, behind the
// schema_leg_go2 tag, so the untagged build keeps its built-in table unchanged
// — a new leg registers its words only in the build that carries it.
func init() {
	reservedLanguages = append(reservedLanguages, struct {
		lang    string
		targets []string
		words   string
	}{
		lang:    "Go2",
		targets: []string{"go2"},
		words:   `break default func interface select case defer go map struct chan else goto package switch const fallthrough if range type continue for import return var`,
	})
	rebuildTargetReserved()
}

// rebuildTargetReserved recomputes targetReserved from reservedLanguages, the
// same fold check.go's package-level initializer does, so a word added by a
// tagged init lands in the map sorted beside every existing language.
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
