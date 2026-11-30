//go:build schema_leg_python2

package check

import (
	"slices"
	"sort"
	"strings"
)

// The python2 port's reserved words (SPEC §4.6). The row is appended here,
// behind the schema_leg_python2 tag, so the untagged internal/check build is
// untouched and the tagged compiler build satisfies
// compiler.requireReservedWords("python2"). targetReserved is recomputed for
// these words in init because the shared var initializer has already run.
func init() {
	const words = "and False None True as assert async await break class continue def del elif else except finally for from global if import in is lambda nonlocal not or pass raise return try while with yield"
	reservedLanguages = append(reservedLanguages, struct {
		lang    string
		targets []string
		words   string
	}{"Python2", []string{"python2"}, words})

	for w := range strings.FieldsSeq(words) {
		langs := targetReserved[w]
		if slices.Contains(langs, "Python2") {
			continue
		}
		langs = append(langs, "Python2")
		sort.Strings(langs)
		targetReserved[w] = langs
	}
}
