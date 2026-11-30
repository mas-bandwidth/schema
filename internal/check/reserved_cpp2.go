//go:build schema_leg_cpp2

package check

import (
	"slices"
	"strings"
)

// The cpp2 port's reserved words (SPEC §4.6). The row is appended here rather
// than edited into check.go's reservedLanguages literal so the untagged build
// keeps its seventeen-language pins unchanged; the schema_leg_cpp2 build adds
// this eighteenth row and rebuilds targetReserved (sorted) so the compiler's
// registration of the cpp2 target (requireReservedWords("cpp2")) succeeds.
func init() {
	reservedLanguages = append(reservedLanguages, struct {
		lang    string
		targets []string
		words   string
	}{
		"Cpp2",
		[]string{"cpp2"},
		`alignas alignof and and_eq asm auto bitand bitor bool break case catch char char8_t char16_t char32_t class compl concept const consteval constexpr constinit const_cast continue co_await co_return co_yield decltype default delete do double dynamic_cast else enum explicit export extern false float for friend goto if inline int long mutable namespace new noexcept not not_eq nullptr operator or or_eq private protected public register reinterpret_cast requires return short signed sizeof static static_assert static_cast struct switch template this thread_local throw true try typedef typeid typename union unsigned using virtual void volatile wchar_t while xor xor_eq`,
	})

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
		slices.Sort(l)
		out[w] = l
	}
	targetReserved = out
}
