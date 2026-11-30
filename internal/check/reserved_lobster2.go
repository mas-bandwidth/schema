//go:build schema_leg_lobster2

package check

import (
	"sort"
	"strings"
)

// The lobster2 reserved words, appended to the one §4.6 table when the target
// is built behind schema_leg_lobster2. The words are the language's keywords
// and literals a generated identifier in it must not take; the row keeps the
// untagged build's table untouched while the tagged `./compiler` build
// satisfies requireReservedWords("lobster2").
func init() {
	reservedLanguages = append(reservedLanguages, struct {
		lang    string
		targets []string
		words   string
	}{"Lobster2", []string{"lobster2"}, "abstract and attribute break case class constructor coroutine def default elif else enum export fn for from guard if import int is let member namespace nil not or pakfile private program resource return struct super switch typeof var while"})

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
