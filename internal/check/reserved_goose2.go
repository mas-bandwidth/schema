//go:build schema_leg_goose2

package check

import (
	"slices"
	"strings"
)

// Goose2's reserved words (SPEC §4.6), the bundled goose v2026.2 language
// reference (docs/lang/goose/goose_spec.md): its keywords and literals. The row
// joins reservedLanguages and updates targetReserved under the
// schema_leg_goose2 build tag, so the untagged `go test ./internal/check` build
// is untouched while the tagged compiler can requireReservedWords("goose2").
const goose2ReservedWords = "as break case const continue defer else enum extern false fn for if import in let loop match mut null pub ref return self static struct super trait true type unsafe use var while"

func init() {
	reservedLanguages = append(reservedLanguages, struct {
		lang    string
		targets []string
		words   string
	}{"Goose2", []string{"goose2"}, goose2ReservedWords})

	for w := range strings.FieldsSeq(goose2ReservedWords) {
		if !slices.Contains(targetReserved[w], "Goose2") {
			targetReserved[w] = append(targetReserved[w], "Goose2")
			slices.Sort(targetReserved[w])
		}
	}
}
