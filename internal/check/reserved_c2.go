//go:build schema_leg_c2

// The c2 target's reserved words (SPEC.md §4.6). c2 is a C-like language, so
// its reserved words are C11's keywords: the compiler's reservedLanguages
// table is the one list every generated identifier is held to, and this file
// adds the c2 row behind the schema_leg_c2 tag so an untagged
// `go test ./internal/check` keeps its built-in pins while a tagged build of
// the compiler satisfies registerBuiltin's requireReservedWords("c2").
package check

import (
	"slices"
	"strings"
)

const c2ReservedWords = `auto break case char const continue default do double else enum extern float for
		goto if inline int long register restrict return short signed sizeof static struct switch
		typedef union unsigned void volatile while _Alignas _Alignof _Atomic _Bool _Complex _Generic
		_Imaginary _Noreturn _Static_assert _Thread_local`

func init() {
	reservedLanguages = append(reservedLanguages, struct {
		lang    string
		targets []string
		words   string
	}{
		"C2",
		[]string{"c2"},
		c2ReservedWords,
	})
	// targetReserved maps each reserved word to the SORTED list of languages
	// that reserve it; fold the c2 row in, keeping every list sorted so the
	// §4.6 diagnostics and ReservedWords stay stable.
	for _, w := range strings.Fields(c2ReservedWords) {
		langs := targetReserved[w]
		langs = append(langs, "C2")
		slices.Sort(langs)
		targetReserved[w] = langs
	}
}
