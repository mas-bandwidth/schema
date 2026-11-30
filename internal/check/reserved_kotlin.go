//go:build schema_leg_kotlin

package check

import (
	"slices"
	"strings"
)

// While the target is opt-in, only its tagged compiler enforces the new row.
func init() {
	row := reservedLanguage{"Kotlin", []string{"kotlin"}, "as break class continue do else false for fun if in interface is null object package return super this throw true try typealias typeof val var when while"}
	reservedLanguages = append(reservedLanguages, row)
	for word := range strings.FieldsSeq(row.words) {
		targetReserved[word] = append(targetReserved[word], row.lang)
		slices.Sort(targetReserved[word])
	}
}
