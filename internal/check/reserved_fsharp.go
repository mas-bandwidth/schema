//go:build schema_leg_fsharp

package check

import (
	"sort"
	"strings"
)

// F#'s reserved words (docs/PORT-FSHARP.md, THE DECISIONS). F# quotes any
// identifier with backticks (`name`), so a keyword costs backticks and never
// a refusal. This row is appended to the one table (check.go, SPEC §4.6) under the
// schema_leg_fsharp tag only, so the untagged build keeps its exact 17 rows and
// `check.ReservedLanguageOf("fsharp")` resolves when the F# target is built in.
const fsharpReserved = `abstract and as assert base begin default delegate do done downcast downto elif else end exception extern false finally fixed for fun function global if in inherit inline interface internal lazy let match member module mutable namespace new not null of open or override private public rec return select static struct then to true try type upcast use val void when while with yield`

func init() {
	reservedLanguages = append(reservedLanguages, struct {
		lang    string
		targets []string
		words   string
	}{"F#", []string{"fsharp"}, fsharpReserved})
	for w := range strings.FieldsSeq(fsharpReserved) {
		langs := targetReserved[w]
		langs = append(langs, "F#")
		sort.Strings(langs)
		targetReserved[w] = langs
	}
}
