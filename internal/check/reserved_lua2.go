//go:build schema_leg_lua2

// Lua2's row in the one §4.6 reserved-word table (SPEC.md §4.6). It lives in
// its own file behind the schema_leg_lua2 tag so an untagged build of the
// checker is untouched, while a tagged compiler build can register the lua2
// target through requireReservedWords. Lua2 is a Lua 5.4 dialect, so its
// reserved words are Lua's; it is a distinct --lang spelling ("lua2") beside
// the existing "lua", so it gets its own row and display name.
package check

import (
	"slices"
	"sort"
	"strings"
)

const lua2ReservedWords = `and break do else elseif end false for function goto if in local nil not or repeat return then true until while`

func init() {
	reservedLanguages = append(reservedLanguages, struct {
		lang    string
		targets []string
		words   string
	}{"Lua2", []string{"lua2"}, lua2ReservedWords})

	// targetReserved is computed from reservedLanguages at package-var time,
	// before init runs, so it does not yet carry the Lua2 row. Fold the row's
	// words in and keep each word's language list sorted, exactly as the
	// package-var computation would have.
	for w := range strings.FieldsSeq(lua2ReservedWords) {
		langs := targetReserved[w]
		if slices.Contains(langs, "Lua2") {
			continue
		}
		langs = append(langs, "Lua2")
		sort.Strings(langs)
		targetReserved[w] = langs
	}
}
