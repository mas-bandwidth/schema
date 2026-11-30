// Swift identifier spelling (docs/PORT-SWIFT.md, IDENTIFIERS). Swift is not a
// row of internal/check's reserved-word table (SPEC §4.6), so the checker
// never refuses a schema name that is a Swift keyword; the emitter escapes it
// here, with the language's own backtick idiom, so the global language-count
// tests stay untouched.
package swift

// swiftKeywords are Swift's reserved words — the keywords and the predeclared
// literal/metatype names a generated declaration would shadow. A name spelled
// here is emitted backtick-escaped: `repeat` for `repeat`.
var swiftKeywords = map[string]bool{
	"associatedtype": true, "class": true, "deinit": true, "enum": true,
	"extension": true, "fileprivate": true, "func": true, "import": true,
	"init": true, "inout": true, "internal": true, "let": true, "open": true,
	"operator": true, "private": true, "protocol": true, "public": true,
	"rethrows": true, "static": true, "struct": true, "subscript": true,
	"typealias": true, "var": true,
	"break": true, "case": true, "continue": true, "default": true,
	"defer": true, "do": true, "else": true, "fallthrough": true,
	"for": true, "guard": true, "if": true, "in": true, "repeat": true,
	"return": true, "switch": true, "where": true, "while": true,
	"as": true, "Any": true, "catch": true, "false": true, "is": true,
	"nil": true, "super": true, "self": true, "Self": true, "throw": true,
	"throws": true, "true": true, "try": true,
	"Type": true, "Protocol": true,
}

// EscapeName returns the Swift spelling of a schema identifier: the name
// itself, backtick-quoted when it is a Swift reserved word. The backtick is
// the language's own escape, so `repeat` is the legal identifier "repeat".
func EscapeName(name string) string {
	if swiftKeywords[name] {
		return "`" + name + "`"
	}
	return name
}
