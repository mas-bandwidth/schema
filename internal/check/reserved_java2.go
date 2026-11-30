//go:build schema_leg_java2

package check

import (
	"slices"
	"sort"
	"strings"
)

// java2ReservedWords is the Java2 reserved-word row (SPEC §4.6): the keywords
// and literals a generated identifier must not take, the contextual words a
// simple identifier cannot safely be (var, yield, record, exports, module),
// and true/null. It is appended to the one reservedLanguages table and folded
// into targetReserved in init, so the checker refuses a schema name in any of
// them whatever target is generated.
const java2ReservedWords = `abstract assert boolean break byte case catch char class const continue default do double else enum exports extends final finally float for goto if implements import instanceof int interface long module native new null package private protected public record return short static strictfp super switch synchronized this throw throws transient true try var void volatile while yield`

func init() {
	reservedLanguages = append(reservedLanguages, struct {
		lang    string
		targets []string
		words   string
	}{"Java2", []string{"java2"}, java2ReservedWords})
	for w := range strings.FieldsSeq(java2ReservedWords) {
		langs := targetReserved[w]
		if slices.Contains(langs, "Java2") {
			continue
		}
		langs = append(langs, "Java2")
		sort.Strings(langs)
		targetReserved[w] = langs
	}
}
