//go:build schema_leg_rust2

package check

import (
	"sort"
	"strings"
)

// The rust2 reserved-word row (SPEC §4.6). It is gated behind
// schema_leg_rust2 so the untagged checker keeps its 17-language built-in pins,
// while the tagged compiler build satisfies compiler.requireReservedWords.
func init() {
	const words = `as async await break const continue crate dyn else enum extern false fn for if impl in let loop match mod move mut pub ref return self Self static struct super trait true type unsafe use where while abstract become box do final macro override priv try typeof unsized virtual yield`

	reservedLanguages = append(reservedLanguages, struct {
		lang    string
		targets []string
		words   string
	}{"Rust2", []string{"rust2"}, words})

	for w := range strings.FieldsSeq(words) {
		langs := targetReserved[w]
		langs = append(langs, "Rust2")
		sort.Strings(langs)
		targetReserved[w] = langs
	}
}
