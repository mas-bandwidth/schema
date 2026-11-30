//go:build schema_leg_scala

package check

import (
    "slices"
    "strings"
)

// While the target is opt-in, only its tagged compiler enforces the new row.
func init() {
    row := reservedLanguage{"Scala", []string{"scala"}, "abstract case catch class def do else enum export extends false final finally for forSome given if implicit import lazy match new null object override package private protected return sealed super then this throw trait true try type val var while with yield"}
    reservedLanguages = append(reservedLanguages, row)
    for word := range strings.FieldsSeq(row.words) {
        targetReserved[word] = append(targetReserved[word], row.lang)
        slices.Sort(targetReserved[word])
    }
}
