// Tests for the table frontend (docs/SPEC-TABLES.md): the refusals that keep the
// table wire sound, and the independence proof — tables move no protocol id.
package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/internal/parser"
	"github.com/mas-bandwidth/schema/v3/internal/tablenames"
	"github.com/mas-bandwidth/schema/v3/ir"
)

func buildUnit(t *testing.T, src string) *ir.Unit {
	t.Helper()
	f, perrs := parser.Parse("Unit.schema", []byte(src))
	if len(perrs) > 0 {
		t.Fatalf("parse: %v", perrs[0])
	}
	u, cerrs := Unit([]SourceFile{{
		Path: "Unit.schema", Name: "Unit.schema", Base: "Unit", Bytes: []byte(src), AST: f,
	}})
	if len(cerrs) > 0 {
		t.Fatalf("check: %v", cerrs[0])
	}
	return u
}

func TestJsonKeyCannotHoldZero(t *testing.T) {
	bad := "package tx\ntable Tab { a int32 | json = \"a\x00b\" }\n"
	errs := checkerErrors(t, bad)
	if len(errs) != 1 || !strings.Contains(errs[0], "U+0000") {
		t.Fatalf("json key containing U+0000: want one named refusal, got %v", errs)
	}

	good := "package tx\ntable Tab { a int32 | json = \"a\x01b\" }\n"
	if got := ir.TableFieldJsonKey(buildUnit(t, good).Tables["Tab"].Fields[0]); got != "a\x01b" {
		t.Fatalf("nearby valid json key = %q", got)
	}
}

// TestTableRefusals is the tables extension of the break-the-language suite:
// every way to misuse a table that the checker provably catches.
func TestTableRefusals(t *testing.T) {
	cases := []struct {
		name string
		want string
		src  string
		// file names the schema file the source is parsed as, for the one
		// refusal that is about a FILE NAME rather than a declaration
		// (docs/SPEC-TABLES.md §8.5). Empty means T.schema.
		file string
	}{
		{name: "a type field cannot reference a table", want: "is a table, not a wire type",
			src: "package tx\ntable Tab { x int32 }\ntype P { tab Tab }\n"},
		{name: "was on a type field is refused by name", want: "was is a table-wire concept",
			src: "package tx\ntype P { speed float32 | was = \"velocity\" }\n"},
		{name: "was naming the field's own current name", want: "names the field's own current name",
			src: "package tx\ntable Tab { speed float32 | was = \"speed\" }\n"},
		{name: "was with an empty string", want: "names nothing",
			src: "package tx\ntable Tab { speed float32 | was = \"\" }\n"},
		{name: "was takes a quoted string", want: "was takes the field's old name as a quoted string",
			src: "package tx\ntable Tab { speed float32 | was = velocity }\n"},
		{name: "json outside a table closure is refused by name", want: "the text form is the table closure's",
			src: "package tx\ntype P { a int32 | json = \"b\" }\n"},
		{name: "json keys collide inside one table", want: "collide on the JSON key",
			src: "package tx\ntable Tab {\n    a int32 | json = \"b\"\n    b int32\n}\n"},
		{name: "two json attributes naming one key", want: "collide on the JSON key",
			src: "package tx\ntable Tab {\n    a int32 | json = \"k\"\n    b int32 | json = \"k\"\n}\n"},
		{name: "json takes a quoted string", want: "json takes the field's text key as a quoted string",
			src: "package tx\ntable Tab { a int32 | json = b }\n"},
		{name: "json with an empty string", want: "json = \"\" names nothing",
			src: "package tx\ntable Tab { a int32 | json = \"\" }\n"},
		// the `&` prefix is the text form's (§16.7): `&node` is how a
		// shared node is named, so no field may take a key that begins with it
		{name: "json key with the reserved prefix", want: "a key beginning with `&` is reserved to the text form",
			src: "package tx\ntable Tab { a int32 | json = \"&a\" }\n"},
		{name: "effective wire ids collide (was aliases a live sibling)", want: "collide on table-wire id",
			src: "package tx\ntable Tab {\n    a int32 | was = \"b\"\n    b int32\n}\n"},
		{name: "a table nesting itself is a composition cycle", want: "type composition cycle",
			src: "package tx\ntable Tab { inner Tab }\n"},
		{name: "a table cycle through a chain", want: "type composition cycle",
			src: "package tx\ntable Aaa { b Bbb }\ntable Bbb { a Aaa }\n"},
		{name: "const(value, bits) in a table body", want: "const(value, bits) is a packet-wire construct",
			src: "package tx\ntable Tab {\n    const(7, 4)\n    x int32\n}\n"},
		{name: "reserved(bits) in a table body", want: "reserved(bits) is a packet-wire construct",
			src: "package tx\ntable Tab {\n    reserved(4)\n    x int32\n}\n"},
		{name: "align in a table body", want: "align is a packet-wire construct",
			src: "package tx\ntable Tab {\n    align\n    x int32\n}\n"},
		// a TABLE arm is legal inside a table closure (docs/SPEC-TABLES.md §2.6) and
		// refused outside one, by name, from both sides: the type body that
		// holds such a union, and the union no table reaches
		{name: "a table-armed union in a type body", want: "a union in a `type` body takes `type` payloads only",
			src: "package tx\ntable Tab { x int32 }\nunion U\n{\n    tab Tab\n}\ntype P { u U }\ntable Holder { u U }\n"},
		{name: "a table-armed union no table reaches", want: "no table reaches U",
			src: "package tx\ntable Tab { x int32 }\nunion U\n{\n    tab Tab\n}\n"},
		{name: "a table-armed union in a type a table reaches", want: "a union in a `type` body takes `type` payloads only",
			src: "package tx\ntable Tab { x int32 }\nunion U\n{\n    tab Tab\n}\ntype P { u U }\ntable Holder { p P }\n"},
		{name: "a table arm holding its own union by value is a cycle", want: "type composition cycle",
			src: "package tx\ntable Tab { u U }\nunion U\n{\n    tab Tab\n}\ntable Holder { u U }\n"},
		{name: "enum max is the declaration's refusal even in a table", want: "takes no | max",
			src: "package tx\nenum E | max = 8\n{ A, B }\ntable Tab { e E }\n"},
		{name: "a keyed array of unions stays a named follow-on", want: "an enum-keyed array of unions",
			src: "package tx\nenum E { A, B }\ntype P { x int32 }\nunion U\n{\n    p P\n}\ntable Tab { us [E]U }\n"},
		{name: "a declaration colliding with the table runtime", want: "generated TABLE-wire runtime",
			src: "package tx\ntable Tab { x int32 }\ntype TableReport { y int32 }\n"},
		{name: "a declaration colliding with generated table codecs", want: "generated TABLE-wire functions",
			src: "package tx\ntable Tab { x int32 }\ntype TabLoad { y int32 }\n"},
		// the Go text-transport helpers (docs/SPEC-TABLES.md §16.8, §11): the Go backend
		// emits <Name>SaveText and <Name>LoadText, so a schema declaring Root and
		// either name must be refused by name at the checker, not redeclared in
		// the generated package
		{name: "a declaration colliding with the text transport's save", want: "TabSaveText",
			src: "package tx\ntable Tab { x int32 }\ntype TabSaveText { y int32 }\n"},
		{name: "a declaration colliding with the text transport's load", want: "TabLoadText",
			src: "package tx\ntable Tab { x int32 }\ntype TabLoadText { y int32 }\n"},
		{name: "a declaration colliding with the mutable-life surface", want: "generated TABLE-wire functions",
			src: "package tx\ntable Tab { x int32 }\ntype TabBuilder { y int32 }\n"},
		// THE FIXED FORM'S SPELLINGS (docs/SPEC-TABLES.md §3.4, §11), and the
		// point of these two rows is the one the whole list rests on: the
		// READ-SIDE BOUNDS are emitted only for a type that declares something
		// bounded, and the names are claimed for a table that declares NOTHING
		// bounded — because adding a `min`, a `max`, a union or an enum is an
		// ordinary edit, and a name free before it must not become a collision
		// after it.
		{name: "a declaration colliding with the fixed form's read-side bounds", want: "generated TABLE-wire functions",
			src: "package tx\ntable Tab { x int32 }\ntype TabFixedBounds { y int32 }\n"},
		{name: "a declaration colliding with the fixed form's per-type bounds body", want: "generated TABLE-wire functions",
			src: "package tx\ntable Tab { x int32 }\ntype TabFixedBoundsBody { y int32 }\n"},
		// THE PER-ENUM IDENTITY PAIR (docs/SPEC-TABLES.md §5, §11). C++ and C#
		// overload the pair on the enum's own type; JavaScript has no
		// overloading and no nested scope to hide it in, so each enum brings
		// TWO module-level bindings named after it. Claimed for every enum of
		// a unit that declares a table, whether or not any field has that type
		// — a name free today must not become a collision the day a table
		// gains one.
		{name: "a declaration colliding with an enum's table identity id", want: "identity pair",
			src: "package tx\nenum Grade { A, B }\ntable Tab { g Grade }\ntype TableEnumIdGrade { y int32 }\n"},
		{name: "a declaration colliding with an enum's table identity value", want: "identity pair",
			src: "package tx\nenum Grade { A, B }\ntable Tab { g Grade }\ntype TableEnumValueGrade { y int32 }\n"},
		{name: "the identity pair is claimed for an enum no table field names", want: "identity pair",
			src: "package tx\nenum Grade { A, B }\ntable Tab { x int32 }\ntype TableEnumIdGrade { y int32 }\n"},
		{name: "a declaration colliding with the text form's generic walk", want: "generated TABLE-wire runtime",
			src: "package tx\ntable Tab { x int32 }\ntype TableJson { y int32 }\n"},
		{name: "a declaration colliding with the block layout check", want: "generated TABLE-wire runtime",
			src: "package tx\ntable Tab { x int32 }\ntype TableBlockLayout { y int32 }\n"},

		// THE RUST CONSTANT SPACE (docs/SPEC-TABLES.md §11). Rust spells a
		// constant SCREAMING_SNAKE, and the spelling is MANY-TO-ONE:
		// TableCookMagic, TABLE_COOK_MAGIC and table_cook_magic all lower to
		// one crate-scope TABLE_COOK_MAGIC. Claiming the registered spelling
		// alone left the other two legal, and what they generated was a pair
		// of ambiguous glob re-exports — the crate built with a warning, the
		// author's own constant was silently shadowed at the crate root, and a
		// CONSUMER naming the symbol failed to compile under
		// ambiguous_glob_imports, which is deny-by-default and
		// future-incompatible.
		{name: "a lowercase const lowering onto a runtime constant", want: "TABLE_COOK_MAGIC",
			src: "package tx\ntable Tab { x int32 }\nconst table_cook_magic = 1\n"},
		{name: "a SCREAMING const lowering onto a runtime constant", want: "TABLE_BLOCK_MAGIC",
			src: "package tx\ntable Tab { x int32 }\nconst TABLE_BLOCK_MAGIC = 1\n"},
		{name: "a lowercase const lowering onto the build version", want: "BUILD_VERSION",
			src: "package tx\ntable Tab { x int32 }\nconst build_version = 1\n"},
		{name: "a lowercase const lowering onto a table's block extent", want: "TAB_BLOCK_MAX_BYTES",
			src: "package tx\ntable Tab { x int32 }\nconst tab_block_max_bytes = 1\n"},

		// ---- pointers (docs/SPEC-TABLES.md §11) ----
		{name: "a pointer to a type is refused by name", want: "may only target a `table`",
			src: "package tx\ntype P { x int32 }\ntable Tab { p *P }\n"},
		{name: "a pointer to an enum is refused by name", want: "may only target a `table`",
			src: "package tx\nenum E { A }\ntable Tab { e *E }\n"},
		{name: "a pointer inside a type body is refused by name", want: "pointers are a TABLE construct",
			src: "package tx\ntable Tab { x int32 }\ntype P { t *Tab }\n"},
		{name: "a pointer field takes no specified default", want: "a pointer field takes no specified default",
			src: "package tx\ntable Node { x int32 }\ntable Tab { head *Node = 0 }\n"},
		// every generated name-first spelling is claimed, including the ones a
		// value-only table never emits: adding a pointer to a table must not
		// turn a legal declaration elsewhere into a collision
		{name: "a declaration colliding with the pointer allocation entry", want: "generated TABLE-wire functions",
			src: "package tx\ntable Node { x int32 }\ntype NodeEmplace { y int32 }\n"},
		{name: "a declaration colliding with the pack walker", want: "generated TABLE-wire functions",
			src: "package tx\ntable Node { x int32 }\ntype NodePack { y int32 }\n"},
		{name: "a declaration colliding with the pack sizer", want: "generated TABLE-wire functions",
			src: "package tx\ntable Node { x int32 }\ntype NodePackMeasure { y int32 }\n"},
		{name: "a declaration colliding with the numbering walk", want: "generated TABLE-wire functions",
			src: "package tx\ntable Node { x int32 }\ntype NodeNumber { y int32 }\n"},
		{name: "a declaration colliding with a load's type-id dispatch", want: "generated TABLE-wire functions",
			src: "package tx\ntable Node { x int32 }\ntype NodeNodeStorage { y int32 }\n"},
		{name: "a declaration colliding with the builder load path", want: "generated TABLE-wire functions",
			src: "package tx\ntable Node { x int32 }\ntype NodeLoadBuilder { y int32 }\n"},
		{name: "a declaration colliding with the cook's read side", want: "generated TABLE-wire functions",
			src: "package tx\ntable Node { x int32 }\ntype NodeOpen { y int32 }\n"},
		{name: "a declaration colliding with the cook's write side", want: "generated TABLE-wire functions",
			src: "package tx\ntable Node { x int32 }\ntype NodeCookMeasure { y int32 }\n"},
		{name: "a declaration colliding with the descriptor storage", want: "generated TABLE-wire functions",
			src: "package tx\ntable Node { x int32 }\ntype NodeTableInfo { y int32 }\n"},
		{name: "a declaration colliding with the descriptor field storage", want: "generated TABLE-wire functions",
			src: "package tx\ntable Node { x int32 }\ntype NodeTableFields { y int32 }\n"},
		{name: "a declaration colliding with the prefill", want: "generated TABLE-wire functions",
			src: "package tx\ntable Node { x int32 }\ntype NodeReset { y int32 }\n"},

		// a table named after a Builder member would emit a header that cannot
		// compile — a member function hides the type name it shares
		{name: "a table named after a builder member", want: "collides with a member of the generated",
			src: "package tx\ntable Alloc { x int32 }\n"},
		{name: "a table named after the builder's lock", want: "collides with a member of the generated",
			src: "package tx\ntable Lock { x int32 }\n"},
		{name: "a table named after the arena member", want: "collides with a member of the generated",
			src: "package tx\ntable arena { x int32 }\n"},

		// ---- optional fields, `?T` (docs/SPEC-TABLES.md §2.3, §11) ----
		{name: "an optional in a type body is refused by name", want: "optionals are a TABLE construct",
			src: "package tx\ntype P { tier ?int32 }\n"},
		{name: "an optional pointer is refused by name", want: "a pointer is ALREADY optional",
			src: "package tx\ntable Node { x int32 }\ntable Tab { head ?*Node }\n"},
		// a BYTE BUFFER is a pointer, and the refusal must quote the spelling
		// the author wrote — `?*bytes`, not the bounded `?bytes(N)` they did
		// not write (docs/SPEC-TABLES.md §2.5)
		{name: "an optional byte buffer names the spelling written", want: "field b: ?*bytes marks a pointer optional",
			src: "package tx\ntable Tab { b ?*bytes }\n"},
		{name: "an optional string buffer names the spelling written", want: "field s: ?*string marks a pointer optional",
			src: "package tx\ntable Tab { s ?*string }\n"},
		{name: "an optional array of pointers is a named follow-on", want: "? on an array of pointers is a named follow-on",
			src: "package tx\ntable Node { x int32 }\ntable Tab { xs ?[..4]*Node }\n"},
		{name: "an optional array of unions is a named follow-on", want: "? on an array of unions is a named follow-on",
			src: "package tx\ntype A { x int32 }\nunion U { a A }\ntable Tab { xs ?[..4]U }\n"},
		{name: "an optional array takes no specified default", want: "an optional field takes no specified default",
			src: "package tx\ntable Tab { xs ?[..4]int32 = 5 }\n"},
		{name: "an optional array whose element closure is variable is a named follow-on", want: "? on a value whose closure is variable-length",
			src: "package tx\ntable Leaf { value int32\n    next *Leaf }\ntable Tab { xs ?[..2]Leaf }\n"},
		{name: "an optional string is a named follow-on", want: "? on string(N) is a named follow-on",
			src: "package tx\ntable Tab { s ?string(8) }\n"},
		{name: "an optional bytes is a named follow-on", want: "? on bytes(N) is a named follow-on",
			src: "package tx\ntable Tab { b ?bytes(8) }\n"},
		{name: "an optional union is refused by name", want: "a union is ALREADY optional",
			src: "package tx\ntype A { x int32 }\nunion U { a A }\ntable Tab { u ?U }\n"},
		{name: "an optional takes no specified default", want: "an optional field takes no specified default",
			src: "package tx\ntable Tab { tier ?int32 = 5 }\n"},
		{name: "a field colliding with an optional's presence companion", want: "the generated presence companion",
			src: "package tx\ntype Inner { x int32 }\ntable Tab {\n    settings ?Inner\n    settings_present bool\n}\n"},

		// ---- enum-keyed arrays, `[E]T` (docs/SPEC-TABLES.md §2.4, §11) ----
		{name: "a keyed array bound naming flags is refused by name", want: "names a `flags` declaration",
			src: "package tx\nflags F { A, B }\ntable Tab { xs [F]int32 }\n"},
		{name: "a bounded enum-keyed array is refused by name", want: "a bounded enum-keyed array is refused",
			src: "package tx\nenum E { A, B }\ntable Tab { xs [..E]int32 }\n"},
		{name: "a ranged enum-keyed array is refused by name", want: "a bounded enum-keyed array is refused",
			src: "package tx\nenum E { A, B }\ntable Tab { xs [1..E]int32 }\n"},
		{name: "a keyed array of pointers stays a named follow-on", want: "an enum-keyed array of pointers",
			src: "package tx\nenum E { A, B }\ntable Node { x int32 }\ntable Tab { kids [E]*Node }\n"},
		{name: "an optional keyed array is a named follow-on", want: "?[E]int32 is a named follow-on",
			src: "package tx\nenum E { A, B }\ntable Tab { xs ?[E]int32 }\n"},
		// a BOUNDED enum-key is refused by §2.4 with the ? and without it, so
		// the keyed refusal's "drop the ?" is not true advice here — dropping
		// the ? alone lands on §2.4's refusal — and both bounded spellings
		// take the refusal that names the bound
		{name: "an optional up-to enum-keyed array names the bound", want: "a BOUNDED enum-keyed array is refused with the ? and without it",
			src: "package tx\nenum E { A, B }\ntable Tab { xs ?[..E]int32 }\n"},
		{name: "an optional ranged enum-keyed array names the bound", want: "a BOUNDED enum-keyed array is refused with the ? and without it",
			src: "package tx\nenum E { A, B }\ntable Tab { xs ?[A..E]int32 }\n"},
		{name: "an optional literal-ranged enum-keyed array names the bound", want: "a BOUNDED enum-keyed array is refused with the ? and without it",
			src: "package tx\nenum E { A, B }\ntable Tab { xs ?[2..E]int32 }\n"},
		// a KEY is a closure vocabulary: it rides under a variant hash exactly
		// as a value does, so the §5 id-collision refusal is owed to it even
		// when the enum reaches the closure ONLY as a key. An enum's | max is
		// refused at its declaration whether or not a key reaches it.
		{name: "enum max on an enum reaching a closure only as a key", want: "takes no | max",
			src: "package tx\nenum E | max = 15 { A, B }\ntable Tab { s [E]int32 }\n"},
		{name: "the key-only max refusal names the enum declaration", want: "enum E takes no | max",
			src: "package tx\nenum E | max = 15 { A, B }\ntable Tab { s [E]int32 }\n"},

		// ---- maps, `map[K]V` (docs/SPEC-TABLES.md §2.8, §11) ----
		//
		// Keys are BOUNDED STRINGS and INTEGERS, and nothing else: a key is an
		// identity, so everything below is refused because it cannot BE one.
		{name: "a map in a type body is refused by name", want: "a MAP is a table-only construct",
			src: "package tx\ntype P { m map[uint32]int32 }\n"},
		// the fixture enum is NOT named E, so the row proves the diagnostic
		// SUBSTITUTES the enum the author wrote rather than printing a literal
		{name: "an enum key is refused naming [E]T", want: "an ENUM key is refused — that is [ShipType]T's job",
			src: "package tx\nenum ShipType { Fighter, Bomber }\ntable Tab { m map[ShipType]int32 }\n"},
		{name: "the enum-key suggestion names the value the author wrote", want: "declare [ShipType]int32, and [ShipType]?int32",
			src: "package tx\nenum ShipType { Fighter, Bomber }\ntable Tab { m map[ShipType]int32 }\n"},
		// AND IT NEVER SUGGESTS A SPELLING THIS CHECKER REFUSES: [E]*T and
		// [E]U are named follow-ons, an array of arrays has no spelling, and
		// a bound silently dropped would name a different declaration
		{name: "the enum-key suggestion keeps the value's array bound", want: "[..4]int32 is not one",
			src: "package tx\nenum ShipType { Fighter, Bomber }\ntable Tab { m map[ShipType][..4]int32 }\n"},
		{name: "the enum-key suggestion never names a keyed array of pointers", want: "*V is not one",
			src: "package tx\nenum ShipType { Fighter, Bomber }\ntable V { a int32 }\ntable Tab { m map[ShipType]*V }\n"},
		{name: "the enum-key suggestion never names a keyed array of unions", want: "U is not one",
			src: "package tx\nenum ShipType { Fighter, Bomber }\ntype A { x int32 }\nunion U { a A }\ntable Tab { m map[ShipType]U }\n"},
		{name: "the enum-key suggestion never names a keyed array of maps", want: "map[uint8]int32 is not one",
			src: "package tx\nenum ShipType { Fighter, Bomber }\ntable Tab { m map[ShipType]map[uint8]int32 }\n"},
		{name: "a bool key is refused by name", want: "a `bool` key is refused — two slots",
			src: "package tx\ntable Tab { m map[bool]int32 }\n"},
		{name: "a float32 key is refused by name", want: "no total order survives a byte compare",
			src: "package tx\ntable Tab { m map[float32]int32 }\n"},
		{name: "a float64 key is refused by name", want: "no total order survives a byte compare",
			src: "package tx\ntable Tab { m map[float64]int32 }\n"},
		{name: "a flags key is refused by name", want: "a mask names a SET, not one thing",
			src: "package tx\nflags F { A, B }\ntable Tab { m map[F]int32 }\n"},
		{name: "a bits(N) key is refused by name", want: "a bits(N) key is refused",
			src: "package tx\ntable Tab { m map[bits(9)]int32 }\n"},
		{name: "a bytes(N) key is refused by name", want: "a bytes(N) key is refused",
			src: "package tx\ntable Tab { m map[bytes(4)]int32 }\n"},
		{name: "a fixed-point key is refused by name", want: "a fixed-point key is refused",
			src: "package tx\ntable Tab { m map[fixed(16, 16)]int32 }\n"},
		{name: "a 128-bit integer key is refused by name", want: "a 128-bit integer is not a map key",
			src: "package tx\ntable Tab { m map[int128]int32 }\n"},
		{name: "a type key is refused by name", want: "a `type` key is refused",
			src: "package tx\ntype P { a int32 }\ntable Tab { m map[P]int32 }\n"},
		{name: "a table key is refused by name", want: "a `table` key is refused",
			src: "package tx\ntable K { a int32 }\ntable Tab { m map[K]int32 }\n"},
		{name: "a pointer key is refused by name", want: "a POINTER key is refused",
			src: "package tx\ntable K { a int32 }\ntable Tab { m map[*K]int32 }\n"},
		{name: "a union key is refused by name", want: "a UNION key is refused",
			src: "package tx\ntype A { x int32 }\nunion U { a A }\ntable Tab { m map[U]int32 }\n"},
		{name: "an optional key is refused by name", want: "an OPTIONAL key is refused",
			src: "package tx\ntable Tab { m map[?uint32]int32 }\n"},
		// NOTHING QUALIFIES A KEY: the grammar takes the spelling so the
		// diagnostic is the page's sentence rather than a parse error
		{name: "a qualification on the key is refused by name", want: "`| max` does not apply to a map KEY",
			src: "package tx\ntable Tab { m map[uint32 | max = 4]int32 }\n"},
		{name: "a min on the key is refused by name", want: "`| min` does not apply to a map KEY",
			src: "package tx\ntable Tab { m map[uint32 | min = 1]int32 }\n"},
		{name: "a default on the key is refused by name", want: "a map KEY takes no default",
			src: "package tx\ntable Tab { m map[uint32 = 5]int32 }\n"},
		// the map itself takes no bound, no default and no attribute: a map's
		// count is unbounded by design; `?map` is the optional map (§2.8),
		// refused only where any map is and beside `| required`
		{name: "a bounded map is refused by name", want: "a map takes no array bound",
			src: "package tx\ntable Tab { m [..4]map[uint32]int32 }\n"},
		{name: "a fixed array of maps is refused by name", want: "a map takes no array bound",
			src: "package tx\ntable Tab { m [4]map[uint32]int32 }\n"},
		{name: "an optional map in a type body is refused by name", want: "a MAP is a table-only construct",
			src: "package tx\ntype P { m ?map[uint32]int32 }\n"},
		{name: "an optional map in a fixed table is refused by name", want: "is a map",
			src: "package tx\nfixed table Tab { m ?map[uint32]int32 }\n"},
		{name: "an optional map marked required is refused by name", want: "| required is refused with ?",
			src: "package tx\ntable Tab { m ?map[uint32]int32 | required }\n"},
		{name: "an optional map as a map's value is refused by name", want: "an optional map as a map's VALUE is refused",
			src: "package tx\ntable Tab { m map[uint8]?map[uint8]int32 }\n"},
		{name: "an optional map claims its presence companion", want: "the generated presence companion",
			src: "package tx\ntable Tab {\n m ?map[uint32]int32\n m_present bool\n}\n"},
		{name: "a default on a map is refused by name", want: "a map takes no specified default",
			src: "package tx\ntable Tab { m map[uint32]int32 = 0 }\n"},
		{name: "an attribute on a map is refused by name", want: "does not apply to a map",
			src: "package tx\ntable Tab { m map[uint32]int32 | max = 4 }\n"},
		// the by-value cycle reaches THROUGH the entry, and a map of *Self is
		// the ordinary legal recursion through a pointer
		{name: "a map of ITSELF closes a by-value cycle", want: "type composition cycle",
			src: "package tx\ntable Tab { m map[uint32]Tab }\n"},
		{name: "a map of a table that holds the map closes one too", want: "type composition cycle",
			src: "package tx\ntable A { m map[uint32]B }\ntable B { n map[uint32]A }\n"},
		// the <Table><Field>Entry name is CLAIMED on the table that declares
		// the map, on the terms <field>_present is claimed for an optional
		{name: "a declared table under the claimed entry name is refused", want: "the entry name is CLAIMED",
			src: "package tx\ntable TabShipsEntry { x int32 }\ntable Tab { ships map[uint32]int32 }\n"},
		{name: "a declared type under the claimed entry name is refused", want: "the entry name is CLAIMED",
			src: "package tx\ntype TabShipsEntry { x int32 }\ntable Tab { ships map[uint32]int32 }\n"},
		// and the REST of the map surface is claimed on the declaring table
		// the same way the block form's row accessors are (§2.8, §11)
		{name: "a declaration under the claimed Find name is refused", want: "TabShipsFind",
			src: "package tx\ntype TabShipsFind { x int32 }\ntable Tab { ships map[uint32]int32 }\n"},
		{name: "a declaration under the claimed IndexFind name is refused", want: "TabShipsIndexFind",
			src: "package tx\nenum TabShipsIndexFind { A, B }\ntable Tab { ships map[uint32]int32 }\n"},
		// and the map's RUNTIME names are claimed as every other runtime
		// name is: whenever a unit declares a table
		{name: "a declaration named TableMap is refused", want: "TABLE-wire runtime",
			src: "package tx\nenum TableMap { A, B }\ntable Tab { x int32 }\n"},
		{name: "a declaration named TableMapIndex is refused", want: "TABLE-wire runtime",
			src: "package tx\nenum TableMapIndex { A, B }\ntable Tab { x int32 }\n"},

		// ---- UNBOUNDED ARRAYS (docs/SPEC-TABLES.md §2.9, §11) ----
		//
		// The element set is `[..N]T`'s exactly, so every refusal below is
		// either the construct's own placement rule or the bounded array's
		// own diagnostic met one spelling over.
		{name: "a []T in a type body is refused by name", want: "an UNBOUNDED ARRAY is a table-only construct",
			src: "package tx\ntype P { xs []int32 }\n"},
		{name: "a []T as a union arm is refused by name", want: "a []T is not an arm",
			src: "package tx\ntable E { a uint32 }\nunion U { xs []E }\ntable Tab { u U }\n"},
		{name: "[..]T names []T as the fix", want: "[..]T is not the unbounded array",
			src: "package tx\ntable E { a uint32 }\ntable Tab { xs [..]E }\n"},
		{name: "[Min..]T names []T as the fix", want: "[Min..]T is not the unbounded array",
			src: "package tx\ntable E { a uint32 }\ntable Tab { xs [0..]E }\n"},
		{name: "?[]T is refused by name", want: "there is no ?[]T",
			src: "package tx\ntable E { a uint32 }\ntable Tab { xs ?[]E }\n"},
		{name: "a default on a []T is refused by name", want: "a []T takes no specified default",
			src: "package tx\ntable Tab { xs []int32 = 0 }\n"},
		// the bounded spellings of the construct itself, and the element set's
		// own four refusals, each on the bounded array's own diagnostic
		{name: "[][]T is an array of arrays", want: "an array of arrays is not supported in v1",
			src: "package tx\ntable Tab { xs [][]int32 }\n"},
		{name: "[..N][]T is an array of arrays", want: "an array of arrays is not supported in v1",
			src: "package tx\ntable Tab { xs [..4][]int32 }\n"},
		{name: "[N][]T is an array of arrays", want: "an array of arrays is not supported in v1",
			src: "package tx\ntable Tab { xs [4][]int32 }\n"},
		{name: "[]map takes the map's own bound refusal", want: "a map takes no array bound",
			src: "package tx\ntable Tab { xs []map[uint32]int32 }\n"},
		{name: "[]*bytes takes the byte buffer's own array refusal", want: "an array of byte buffers is a named follow-on",
			src: "package tx\ntable Tab { xs []*bytes }\n"},
		// a table that holds a [] of ITSELF by value closes a by-value cycle,
		// and a []*Self is the ordinary legal recursion through a pointer
		{name: "a [] of ITSELF closes a by-value cycle", want: "type composition cycle",
			src: "package tx\ntable Tab { xs []Tab }\n"},
		{name: "a [] of a table that holds one closes a by-value cycle too", want: "type composition cycle",
			src: "package tx\ntable A { xs []B }\ntable B { ys []A }\n"},
		// AN UNBOUNDED ARRAY CLAIMS THREE NAMES against its field, and the
		// difference from the map's eight is the key on both sides
		{name: "a declaration under the claimed Add name is refused", want: "TabXsAdd",
			src: "package tx\ntable TabXsAdd { a int32 }\ntable Tab { xs []int32 }\n"},
		{name: "a declaration under the claimed Each name is refused", want: "TabXsEach",
			src: "package tx\ntype TabXsEach { a int32 }\ntable Tab { xs []int32 }\n"},
		{name: "a declaration under the claimed Erase name is refused", want: "TabXsErase",
			src: "package tx\nenum TabXsErase { A, B }\ntable Tab { xs []int32 }\n"},
		{name: "a declaration named TableList is refused", want: "TABLE-wire runtime",
			src: "package tx\nenum TableList { A, B }\ntable Tab { x int32 }\n"},

		{name: "a pointer to an undeclared table", want: "undefined type",
			src: "package tx\ntable Tab { head *Ghost }\n"},
		{name: "by-value recursion stays refused with pointers in the language",
			want: "type composition cycle",
			src:  "package tx\ntable Node { x int32\n  self Node }\n"},
		{name: "by-value recursion through a chain stays refused",
			want: "type composition cycle",
			src:  "package tx\ntable A { b B }\ntable B { a A }\n"},

		// the Dart backend's table verbs are MEMBERS of the value, so a field
		// whose Dart spelling is one of them is refused on every closure member
		{name: "a table field spelled as a Dart table verb", want: "collides with the generated Dart table verb `measure`",
			src: "package tx\ntable Tab { measure int32 }\n"},
		{name: "a type a table reaches, with a field spelled as a Dart table verb", want: "collides with the generated Dart table verb `toJson`",
			src: "package tx\ntype P { to_json int32 }\ntable Tab { p P }\n"},

		// THE UNIT REGISTRY (docs/SPEC-TABLES.md §8.3, §8.5, §11), three
		// refusals the view brought and nothing held
		{name: "a declaration colliding with a unit-scope registry name", want: "generated unit registry",
			src: "package tx\ntype ViewVariant { x int32 }\n"},
		{name: "the C unit registry function in a table-free unit", want: "generated unit registry",
			src: "package tx\ntype unit_view { x int32 }\n"},
		{name: "the JavaScript package-derived variable registry", want: "generated JavaScript unit registry",
			src: "package t\ntable Root { value *bytes }\ntype TUnitRegistry { x int32 }\n"},
		{name: "a declaration colliding with an out-of-closure type's view descriptor", want: "generated view descriptor",
			src: "package tx\ntable Tab { x int32 }\ntype Orphan { y int32 }\ntype OrphanTableFields { z int32 }\n"},
		{name: "a schema file named for the unit's view file", want: "the same name as the unit's view file",
			file: "TView.schema", src: "package t\ntable Tab { x int32 }\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			file := tc.file
			if file == "" {
				file = "T.schema"
			}
			errs := runUnit(t, map[string]string{file: tc.src})
			if len(errs) == 0 {
				t.Fatalf("expected a diagnostic containing %q, got none", tc.want)
			}
			for _, e := range errs {
				if strings.Contains(e.Error(), tc.want) {
					return
				}
			}
			t.Fatalf("no diagnostic contains %q; got: %v", tc.want, errs)
		})
	}
}

// TestDartVerbClaimNeedsATable: the Dart member-verb claim is a table-wire
// claim, and a table-free unit keeps `measure`, `to_json` and the rest for its
// own fields.
func TestDartVerbClaimNeedsATable(t *testing.T) {
	buildUnit(t, "package tx\ntype P { measure int32\n  to_json int32 }\n")
}

// TestTableRuntimeClaimSplitsOnTheViewFile (schema#672, narrowing #363): the
// registry is claimed in TWO scopes, and the split follows the one reason
// docs/SPEC-TABLES.md:560 gives for an every-unit claim.
//
// The VIEW FILE's descriptor surface is claimed in EVERY unit: a table-free
// unit's view defines those names (§8.2), so a name free today would be a
// collision the day the view is emitted. The REST of the registry, meaning
// the announcement vocabulary, the refusal vocabulary, the accelerators'
// runtimes and the cooked form's names, is defined by the generated TABLE
// sources and by nothing else, so it is claimed where those sources are written: in a unit
// that declares a table.
func TestTableRuntimeClaimSplitsOnTheViewFile(t *testing.T) {
	// (1) the view file's own names, refused with no table in sight, and the
	// diagnostic says WHY a table-free unit is refused
	allClaimedInEveryUnit := tablenames.ClaimedInEveryUnit()
	if len(allClaimedInEveryUnit) == 0 {
		t.Fatal("tablenames.ClaimedInEveryUnit() is empty: the loop below would check nothing")
	}
	for _, name := range allClaimedInEveryUnit {
		src := "package tx\ntype " + name + " { y int32 }\n"
		errs := runUnit(t, map[string]string{"T.schema": src})
		if len(errs) == 0 {
			t.Errorf("a table-free unit declaring %s was accepted: the view file defines it (docs/SPEC-TABLES.md §8.2)", name)
			continue
		}
		if !strings.Contains(errs[0].Error(), "view file") {
			t.Errorf("%s is refused in a table-free unit, but the diagnostic does not name the view file: %v", name, errs[0])
		}
	}
	// (2) the rest of the registry is the table sources', so a packet-only
	// unit draws no runtime claim from any of those names. A few of them
	// trip an unrelated refusal on their spelling alone (the C macro space,
	// Go's export casing), so what is asserted is the CLAIM's absence rather
	// than a clean unit.
	allClaimedWithATable := tablenames.ClaimedWithATable()
	if len(allClaimedWithATable) == 0 {
		t.Fatal("tablenames.ClaimedWithATable() is empty: the loop below would check nothing")
	}
	for _, name := range allClaimedWithATable {
		src := "package tx\ntype Holder { y int32 }\nenum " + name + " { A, B }\n"
		for _, e := range runUnit(t, map[string]string{"T.schema": src}) {
			if strings.Contains(e.Error(), "TABLE-wire runtime") || strings.Contains(e.Error(), "view file") {
				t.Errorf("a packet-only unit declaring %s drew the table claim: %v", name, e)
			}
		}
	}
	// (3) and every one of them is refused the moment a table rides
	allClaimedWithATables := tablenames.ClaimedWithATable()
	if len(allClaimedWithATables) == 0 {
		t.Fatal("tablenames.ClaimedWithATable() is empty: the loop below would check nothing")
	}
	for _, name := range allClaimedWithATables {
		src := "package tx\ntable Tab { x int32 }\nenum " + name + " { A, B }\n"
		errs := runUnit(t, map[string]string{"T.schema": src})
		if len(errs) == 0 {
			t.Errorf("a unit with a table declaring %s was accepted: the generated table sources define that name", name)
		}
	}
	// (4) THE #363 PAIR, measured. TABLE_COOK_MAGIC and TableReport are not
	// names a table-free unit's outputs define and not names the view file
	// spells, so the refusal #363 gave them narrows to a unit with a table.
	if errs := runUnit(t, map[string]string{"T.schema": "package tx\nconst TABLE_COOK_MAGIC = 7\ntype TableReport { y int32 }\n"}); len(errs) > 0 {
		t.Errorf("a table-free unit must keep TABLE_COOK_MAGIC and TableReport: %v", errs)
	}
	if errs := runUnit(t, map[string]string{"T.schema": "package tx\ntable Tab { x int32 }\nconst TABLE_COOK_MAGIC = 7\n"}); len(errs) == 0 {
		t.Error("a unit with a table declaring TABLE_COOK_MAGIC was accepted")
	}
	// and the RUST CONSTANT SPACE is claimed on the same terms as the
	// spelling it lowers from: beside a table, and not before
	for _, name := range []string{"table_cook_magic", "TABLE_BLOCK_MAGIC", "build_version"} {
		free := "package tx\nconst " + name + " = 1\ntype P { x int32 }\n"
		if errs := runUnit(t, map[string]string{"T.schema": free}); len(errs) > 0 {
			t.Errorf("a table-free unit must keep %s: %v", name, errs)
		}
		beside := "package tx\ntable Tab { x int32 }\nconst " + name + " = 1\n"
		if errs := runUnit(t, map[string]string{"T.schema": beside}); len(errs) == 0 {
			t.Errorf("a unit with a table declaring %s was accepted", name)
		}
	}
	// and a name that lowers onto NO runtime constant stays the author's, in
	// a table-free unit and beside a table alike: the claim is the registry's
	// list and nothing wider
	for _, src := range []string{
		"package tx\nconst tab_block_max_bytes = 1\ntype P { x int32 }\n",
		"package tx\ntable Holder { x int32 }\nconst tab_block_max_bytes = 1\n",
	} {
		if errs := runUnit(t, map[string]string{"T.schema": src}); len(errs) > 0 {
			t.Errorf("a name the runtime does not spell must stay legal: %v", errs)
		}
	}
}

// TestRustConstantSpaceIsClaimedForEveryRuntimeConstant is the SELF-MAINTAINING
// half: every registered name the Rust backend spells as a crate-scope constant
// is refused in the MAPPED space, whatever spelling the schema uses to reach
// it. A registry entry somebody adds without the mapped claim fails here.
//
// It walks the registry rather than a list of its own, so the two cannot
// disagree — the same reason internal/check reads tablenames rather than
// keeping a second copy.
func TestRustConstantSpaceIsClaimedForEveryRuntimeConstant(t *testing.T) {
	names := tablenames.RustConstants()
	if len(names) == 0 {
		t.Fatal("the registry names no Rust crate-scope constant at all — the registry, not the claim, is what broke")
	}
	for _, name := range names {
		lowered := strings.ToLower(ir.RustConstName(name))
		src := "package tx\ntable Tab { x int32 }\nconst " + lowered + " = 1\n"
		errs := runUnit(t, map[string]string{"T.schema": src})
		if len(errs) == 0 {
			t.Errorf("a declaration named %s was accepted beside a table — it lowers to the runtime's own %s, "+
				"and the generated crate would carry two glob re-exports of that symbol; internal/check must "+
				"claim the Rust constant space for every tablenames.RustConstants() entry",
				lowered, ir.RustConstName(name))
			continue
		}
		named := false
		for _, e := range errs {
			if strings.Contains(e.Error(), ir.RustConstName(name)) {
				named = true
			}
		}
		if !named {
			t.Errorf("%s is refused, but the diagnostic does not name the symbol %s it collides with: %v",
				lowered, ir.RustConstName(name), errs)
		}
	}
}

const tablelessSrc = `package probe

const MaxItems = 16

enum Kind { Alpha, Beta }

type Point
{
    x float32
    y float32
}

type Packet
{
    kind  Kind
    items [..MaxItems]Point
}
`

// TestKeyedSpellingIsTheSameTypeWire: on the TYPE wire `[E]T` IS `[E.Max]T` —
// positional, bitpacked, one slot per NAMED VARIANT and nothing for None. The
// two spellings must project identically and carry one protocol id, or a keyed
// array would be a packet-wire edit dressed as a table-wire feature.
func TestKeyedSpellingIsTheSameTypeWire(t *testing.T) {
	const keyed = `package probe

enum Kind { Alpha, Beta }

type Board
{
    per_kind [Kind]int32
}
`
	const spelled = `package probe

enum Kind { Alpha, Beta }

type Board
{
    per_kind [Kind.Max]int32
}
`
	a := buildUnit(t, keyed)
	b := buildUnit(t, spelled)
	if ir.WireProjection(a) != ir.WireProjection(b) {
		t.Fatalf("[E]T and [E.Max]T project differently:\n--- [E]T ---\n%s\n--- [E.Max + 1]T ---\n%s",
			ir.WireProjection(a), ir.WireProjection(b))
	}
	if a.ProtocolId != b.ProtocolId {
		t.Fatalf("[E]T and [E.Max]T carry different protocol ids %#x != %#x", a.ProtocolId, b.ProtocolId)
	}
	// and the resolved bound is the slot count: one per named variant, and
	// nothing for None (docs/SPEC-TABLES.md §2.4)
	f := a.Structs["Board"].Fields[0]
	if f.Array != ir.ArrayFixed || f.ArrayBound != 2 || f.KeyEnum != "Kind" {
		t.Fatalf("keyed field resolved wrong: array=%v bound=%d key=%q", f.Array, f.ArrayBound, f.KeyEnum)
	}
}

// TestTablesMoveNoProtocolId is the independence requirement: packets and
// tables version independently, so ADDING a table (and everything in its
// closure that was already there) moves neither the projection nor the id —
// and neither does EDITING one.
func TestTablesMoveNoProtocolId(t *testing.T) {
	withTable := tablelessSrc + `
fixed table Config
{
    scale  float32 = 1.0
    points [..8]Point
}
`
	editedTable := tablelessSrc + `
fixed table Config
{
    scale   float32 = 2.0
    points  [..8]Point
    comment string(32)
}
`
	// the table-body constructs are table-wire only: an optional field and an
	// enum-keyed array move no packet byte either
	keyedTable := tablelessSrc + `
fixed table Config
{
    scale   float32 = 2.0
    points  [..8]Point
    comment string(32)
    slots   [Kind]Point
    origin  ?Point
}
`
	base := buildUnit(t, tablelessSrc)
	added := buildUnit(t, withTable)
	edited := buildUnit(t, editedTable)
	keyed := buildUnit(t, keyedTable)

	if ir.WireProjection(base) != ir.WireProjection(added) {
		t.Fatalf("adding a table changed the wire projection:\n--- without ---\n%s\n--- with ---\n%s",
			ir.WireProjection(base), ir.WireProjection(added))
	}
	if base.ProtocolId != added.ProtocolId {
		t.Fatalf("adding a table moved the protocol id %#x -> %#x", base.ProtocolId, added.ProtocolId)
	}
	if added.ProtocolId != edited.ProtocolId {
		t.Fatalf("editing a table moved the protocol id %#x -> %#x", added.ProtocolId, edited.ProtocolId)
	}
	if ir.WireProjection(base) != ir.WireProjection(keyed) {
		t.Fatalf("an optional field or a keyed array changed the wire projection:\n--- without ---\n%s\n--- with ---\n%s",
			ir.WireProjection(base), ir.WireProjection(keyed))
	}
	if base.ProtocolId != keyed.ProtocolId {
		t.Fatalf("an optional field or a keyed array moved the protocol id %#x -> %#x", base.ProtocolId, keyed.ProtocolId)
	}
}

// TestJsonKeyMovesNoWire is §16.3's independence requirement: the text form's
// key is the TEXT's vocabulary and the wire id is the WIRE's, so declaring a
// json key moves no byte on either wire — not a table field's id, not the
// packet projection, not the protocol id. Keys are the text's business.
func TestJsonKeyMovesNoWire(t *testing.T) {
	plain := tablelessSrc + `
fixed table Config
{
    ship_type int32
    label     string(32)
}
type Weighted
{
    weight float32
}
`
	keyed := tablelessSrc + `
fixed table Config
{
    ship_type int32      | json = "type"
    label     string(32) | json = "name"
}
type Weighted
{
    weight float32
}
`
	before := buildUnit(t, plain)
	after := buildUnit(t, keyed)

	if ir.WireProjection(before) != ir.WireProjection(after) {
		t.Fatalf("a json key changed the wire projection:\n--- without ---\n%s\n--- with ---\n%s",
			ir.WireProjection(before), ir.WireProjection(after))
	}
	if before.ProtocolId != after.ProtocolId {
		t.Fatalf("a json key moved the protocol id %#x -> %#x", before.ProtocolId, after.ProtocolId)
	}
	for i, f := range after.Tables["Config"].Fields {
		was := before.Tables["Config"].Fields[i]
		if ir.TableFieldId(f) != ir.TableFieldId(was) {
			t.Errorf("field %s: a json key moved the table-wire id %#04x -> %#04x",
				f.Name, ir.TableFieldId(was), ir.TableFieldId(f))
		}
		if ir.TableFieldId(f) != ir.FieldId(f.Name) {
			t.Errorf("field %s: the wire id is not the hash of the SCHEMA name", f.Name)
		}
	}
	// and the key itself is what the walk reads and writes under
	if got := ir.TableFieldJsonKey(after.Tables["Config"].Fields[0]); got != "type" {
		t.Errorf("json key = %q, want %q", got, "type")
	}
	// a field with no attribute keys under its own name
	if got := ir.TableFieldJsonKey(before.Tables["Config"].Fields[0]); got != "ship_type" {
		t.Errorf("default json key = %q, want the field name", got)
	}
}

// TestTableFieldIds pins the id function and the was override.
func TestTableFieldIds(t *testing.T) {
	// frozen values: the id is WIRE FORMAT — a change here breaks every
	// stored table on earth
	pins := map[string]uint16{
		"velocity": 0x2e46,
		"damage":   0x15a9,
		"name":     0x30df,
	}
	for name, want := range pins {
		if got := ir.FieldId(name); got != want {
			t.Errorf("FieldId(%q) = %#04x, want %#04x — the table-wire id function moved", name, got, want)
		}
	}

	u := buildUnit(t, "package tx\ntable Tab { speed float32 | was = \"velocity\" }\n")
	f := u.Tables["Tab"].Fields[0]
	if got := ir.TableFieldId(f); got != ir.FieldId("velocity") {
		t.Errorf("was alias not honored: id %#04x, want hash of the old name %#04x", got, ir.FieldId("velocity"))
	}
	if ir.TableFieldId(f) == ir.FieldId("speed") {
		t.Error("was alias ignored — the renamed field kept its new-name id")
	}
}

// TestTablesInvisibleToPacketIR: tables live beside the decl stream, never in
// it — Structs, File.Decls and the projection must not see them.
func TestTablesInvisibleToPacketIR(t *testing.T) {
	u := buildUnit(t, tablelessSrc+"\ntable Config { scale float32 = 1.0 }\n")
	if _, leaked := u.Structs["Config"]; leaked {
		t.Fatal("a table leaked into Unit.Structs — the packet backends would emit it")
	}
	if u.Tables["Config"] == nil {
		t.Fatal("the table is missing from Unit.Tables")
	}
	for _, f := range u.Files {
		for _, d := range f.Decls {
			if st, ok := d.(*ir.Struct); ok && st.IsTable {
				t.Fatal("a table leaked into File.Decls — the packet backends would emit it")
			}
		}
	}
	if strings.Contains(ir.WireProjection(u), "Config") {
		t.Fatal("a table leaked into the wire projection — the protocol id depends on it")
	}
}

// TestTableModeDerivation: the mode is DERIVED, never declared. Fixed-size is
// the pointer-free by-value closure — a plain struct, exactly as every table
// was before pointers existed. Variable-length is a pointer anywhere in that
// closure, and the mode propagates UP through by-value nesting only
// (docs/SPEC-TABLES.md §2).
func TestTableModeDerivation(t *testing.T) {
	u := buildUnit(t, `package tx

type Plain
{
    x int32
}

fixed table Leaf
{
    v int32
}

table Node
{
    v    int32
    next *Node
}

table HoldsPointer
{
    head *Leaf
}

table NestsVariable
{
    inner Node
}

table ArrayOfVariable
{
    kids [..4]Node
}

fixed table StaysFixed
{
    leaf  Leaf
    p     Plain
    items [..4]int32
}
`)
	variable := ir.VariableTables(u)
	for _, name := range []string{"Node", "HoldsPointer", "NestsVariable", "ArrayOfVariable"} {
		if !variable[name] {
			t.Errorf("%s should derive VARIABLE-LENGTH (a pointer in its by-value closure)", name)
		}
	}
	for _, name := range []string{"Leaf", "StaysFixed", "Plain"} {
		if variable[name] {
			t.Errorf("%s should stay FIXED-SIZE — no pointer in its by-value closure, so it pays for none of the machinery", name)
		}
	}

	// pointing AT a variable table does not make the pointer's owner's
	// NESTER variable through the pointer edge — only the declaring table
	targets := ir.PointerTargets(u)
	if !targets["Node"] || !targets["Leaf"] {
		t.Errorf("pointer targets missing: %v", targets)
	}
	if targets["StaysFixed"] {
		t.Error("StaysFixed is nobody's pointer target")
	}
}

// TestPointerRecursionIsLegal: recursion through a POINTER edge is the whole
// point of the freedom tables were given — the by-value cycle refusal must
// exempt it (docs/SPEC-TABLES.md §2).
func TestPointerRecursionIsLegal(t *testing.T) {
	u := buildUnit(t, "package tx\ntable Node\n{\n    v    int32\n    next *Node\n}\n")
	f := u.Tables["Node"].Fields[1]
	if !f.Type.Pointer {
		t.Fatal("the *Node field did not resolve as a pointer")
	}
	if f.Type.Ref == nil || f.Type.Name != "Node" {
		t.Fatalf("the pointer's target did not resolve: %+v", f.Type)
	}
}

// TestCanonicalRootTableNameIsLegal: `table Root` is this spec's own canonical
// example, and the expressiveness gate (§12) is written around a root table.
// The generated builder's accessors are GetRoot/AsConst precisely so that the
// name stays available — a member function would otherwise hide the type name
// it shares and the header would not compile.
func TestCanonicalRootTableNameIsLegal(t *testing.T) {
	u := buildUnit(t, "package tx\ntable Node\n{\n    v    int32\n    next *Node\n}\n\ntable Root\n{\n    head *Node\n}\n")
	if u.Tables["Root"] == nil {
		t.Fatal("table Root did not survive checking")
	}
	if !ir.VariableTables(u)["Root"] {
		t.Error("table Root did not derive VARIABLE-LENGTH")
	}
}

// TestRetiredOpenWalkIsFree: `<X>OpenWalk` named wire v1's validating walk, and
// §7's Open is a header match with NO WALK IN IT — so the name went with the
// design and the claim went with the name (docs/SPEC-TABLES.md §7, §11). A claim
// nothing needs takes a name away from every schema for free, and this is the
// one direction the claim list cannot police itself in: an unclaimed name is
// invisible unless something asks for it.
func TestRetiredOpenWalkIsFree(t *testing.T) {
	u := buildUnit(t, "package tx\ntable Node { x int32 }\ntype NodeOpenWalk { y int32 }\n")
	if u.Structs["NodeOpenWalk"] == nil {
		t.Fatal("type NodeOpenWalk did not survive checking: the retired claim is still being made")
	}
}

// TestTableWideExtents: the table wire carries u32 lengths and u32 counts, so
// an extent past 65535 is ordinary — the ceiling is the language's own int32
// storage cap, not a wire ceiling (docs/SPEC-TABLES.md §2.2, §3).
func TestTableWideExtents(t *testing.T) {
	cases := map[string]string{
		"a string past 65535":       "package tx\ntable Tab { s string(70000) }\n",
		"bytes past 65535":          "package tx\ntable Tab { b bytes(100000) }\n",
		"an array count past 65535": "package tx\ntable Tab { xs [..70000]int32 }\n",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			if errs := runUnit(t, map[string]string{"T.schema": src}); len(errs) > 0 {
				t.Fatalf("an extent past 65535 must be legal on the table wire: %v", errs)
			}
		})
	}
}

// TestTableVariantIds pins the variant/arm id function: variants ride under
// the SAME fold field names take, so one implementation serves both.
func TestTableVariantIds(t *testing.T) {
	for _, name := range []string{"Gold", "buff", "Silver"} {
		if ir.VariantId(name) != ir.FieldId(name) {
			t.Errorf("VariantId(%q) diverged from the field-id fold", name)
		}
	}
	// frozen: the variant id is WIRE FORMAT
	pins := map[string]uint16{"Bronze": 0x3407, "Silver": 0xa3e7, "Gold": 0xda27}
	for name, want := range pins {
		if got := ir.VariantId(name); got != want {
			t.Errorf("VariantId(%q) = %#04x, want %#04x — the table-wire variant id function moved", name, got, want)
		}
	}
}

// TestTableFileDag is docs/SPEC-TABLES.md §11's cross-file DAG rule, held in the
// FRONT END so every target refuses the same units. C++ makes the consequence
// concrete — the generated <A>Table.h and <B>Table.h would have to include
// each other — but a unit legal under one target and illegal under another is
// the trap the rule exists to prevent, so the check does not live in a
// backend. Nothing downstream can disagree with it: no Generator runs until
// check.Unit succeeds.
func TestTableFileDag(t *testing.T) {
	t.Run("a two-file cycle is refused, naming the closing declaration", func(t *testing.T) {
		errs := runUnit(t, map[string]string{
			"A.schema": "package px\ntable AlphaHolder { b Beta }\ntable Alpha { v int32 }\n",
			"B.schema": "package px\ntable Beta { a Alpha }\n",
		})
		if len(errs) == 0 {
			t.Fatal("a cross-file table reference cycle was accepted")
		}
		for _, e := range errs {
			if strings.Contains(e.Error(), "cross-file table reference cycle") &&
				strings.Contains(e.Error(), "Beta closes") {
				return
			}
		}
		t.Fatalf("no diagnostic names the cycle and its closing declaration: %v", errs)
	})

	t.Run("a cycle closed through a union arm is refused", func(t *testing.T) {
		errs := runUnit(t, map[string]string{
			"A.schema": "package px\ntable Holder { b Beta }\ntype Leaf { v int32 }\n",
			"B.schema": "package px\nunion Pick\n{\n    leaf Leaf\n}\ntable Beta { p Pick }\n",
		})
		if len(errs) == 0 {
			t.Fatal("a cycle closed through a union arm was accepted")
		}
		for _, e := range errs {
			if strings.Contains(e.Error(), "cross-file table reference cycle") {
				return
			}
		}
		t.Fatalf("no diagnostic names the cycle: %v", errs)
	})

	// the controls: only edges that LEAVE a file are graphed, so an acyclic
	// cross-file graph and same-file pointer recursion both stay legal
	t.Run("an acyclic cross-file graph is legal", func(t *testing.T) {
		if errs := runUnit(t, map[string]string{
			"A.schema": "package px\ntable Holder { b Beta }\n",
			"B.schema": "package px\ntable Beta { v int32 }\n",
		}); len(errs) > 0 {
			t.Fatalf("an acyclic cross-file table graph must be legal: %v", errs)
		}
	})

	t.Run("same-file recursion through a pointer stays legal", func(t *testing.T) {
		if errs := runUnit(t, map[string]string{
			"A.schema": "package px\ntable Node { v int32\n  next *Node }\n",
		}); len(errs) > 0 {
			t.Fatalf("same-file pointer recursion must stay legal: %v", errs)
		}
	})

	t.Run("a table-free unit is not graphed at all", func(t *testing.T) {
		if errs := runUnit(t, map[string]string{
			"A.schema": "package px\ntype Holder { b Beta }\n",
			"B.schema": "package px\ntype Beta { v int32 }\n",
		}); len(errs) > 0 {
			t.Fatalf("a table-free unit must not be graphed: %v", errs)
		}
	})
}

// TestSpecSection11EqualsTheChecker holds docs/SPEC-TABLES.md §11's suffix
// lists to `tableGeneratedVerbs`, in both directions and spelling for
// spelling.
//
// THE PAGE CLAIMS THIS OF ITSELF — "the three lists here are
// `tableGeneratedVerbs` entire" — and a claim a page makes about the code is
// exactly the claim that rots quietly. It did: a blind reader counted 33
// spellings on the page against the checker's 40, because the C backend's
// seven were added to the checker and never written down. A name the page
// states and the checker does not claim is a name a user may take and then
// find their generated code will not compile; a name the checker claims and
// the page does not state is a name taken from every schema with no notice.
//
// The page is parsed rather than restated here: the three fenced blocks are
// its own text, so a list edited on one side and not the other fails.
func TestSpecSection11EqualsTheChecker(t *testing.T) {
	page, err := os.ReadFile(filepath.Join("..", "..", "docs", "SPEC-TABLES.md"))
	if err != nil {
		t.Fatalf("SPEC-TABLES.md: %v", err)
	}
	// the three suffix blocks: the base set, the block form's, and the C
	// backend's. Each opens with a line naming its first spelling, which is
	// what anchors the scan to the right fences.
	stated := map[string]bool{}
	lines := strings.Split(string(page), "\n")
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed != "Measure  MeasureBody  Save  SaveBody  SaveBodyFields  Load  LoadBody" &&
			trimmed != "Block  BlockStorage  BlockBegin  BlockBytes  BlockMaxBytes  BlockOpen" &&
			trimmed != "BuilderInit  BuilderShutdown  BuilderLock  BuilderRoot" {
			continue
		}
		for _, body := range lines[i:] {
			if strings.Contains(body, "```") {
				break
			}
			for word := range strings.FieldsSeq(body) {
				stated[word] = true
			}
		}
	}
	if len(stated) == 0 {
		t.Fatal("§11's suffix blocks were not found in the page at all — the scan, not the page, is what broke")
	}

	held := map[string]bool{}
	for _, verb := range tableGeneratedVerbs {
		held[verb] = true
	}
	for verb := range held {
		if !stated[verb] {
			t.Errorf("the checker claims the suffix %q and §11 does not state it — a name taken from every "+
				"schema with no notice on the page; add it to the section's lists", verb)
		}
	}
	for verb := range stated {
		if !held[verb] {
			t.Errorf("§11 states the suffix %q and the checker does not claim it — a user may declare that "+
				"name and find the generated code will not compile; add it to tableGeneratedVerbs", verb)
		}
	}
	if len(stated) != len(held) {
		t.Errorf("§11 states %d suffixes and the checker holds %d", len(stated), len(held))
	}
}

// TestTableArmsAndTablesLeaveTheIdAlone is §2.6's rule beside §10's boundary,
// under the reachability scoping (SPEC §3.1, §3.2). A TABLE's own fields never
// project, and neither does a union only a table closure reaches: it has no
// packet encoding, so declaring one, growing it, retyping an arm and adding a
// scalar arm all leave the protocol id exactly where it was. The independence
// that matters therefore holds at full width — NO table edit reaches this id.
//
// A union with a TABLE ARM is the case SPEC §3.1 excludes whole, and the
// exclusion needs no rule of its own: such a union is a table-closure
// construct, a `type` body refuses one by name, and the closure never reaches
// it.
func TestTableArmsAndTablesLeaveTheIdAlone(t *testing.T) {
	withTables := tablelessSrc + `
fixed table Open { path string(16) }
fixed table Save { path string(16) }
union Body
{
    open Open
}
fixed table Msg { body Body }
`
	moreArms := tablelessSrc + `
fixed table Open { path string(16) }
fixed table Save { path string(16) }
union Body
{
    open Open
    save Save
}
fixed table Msg { body Body }
`
	grownTable := strings.Replace(moreArms, "table Open { path string(16) }", "table Open {\n    path string(16)\n    line uint32\n}", 1)
	scalarArm := strings.Replace(moreArms, "    save Save\n", "    save Save\n    seq  uint32\n", 1)

	base := buildUnit(t, tablelessSrc)
	for _, tc := range []struct {
		name   string
		source string
	}{
		{"declaring a union a table holds", withTables},
		{"adding an arm to it", moreArms},
		{"adding a SCALAR arm to it", scalarArm},
		{"growing a table the union names", grownTable},
	} {
		if got := buildUnit(t, tc.source).ProtocolId; got != base.ProtocolId {
			t.Fatalf("%s moved the protocol id %#x -> %#x — no `type` reaches this union, so no packet byte moved and no redeploy is owed (§10)",
				tc.name, base.ProtocolId, got)
		}
	}
	two := buildUnit(t, moreArms)
	if strings.Contains(ir.WireProjection(two), "union Body") {
		t.Fatal("a union only a table closure reaches is in the projection — a table edit would reach the connect gate")
	}
	un := two.TableUnions["Body"]
	if un == nil || !un.HasTableArm() || len(un.Variants) != 2 || !un.Variants[1].Ref.IsTable {
		t.Fatalf("Body did not resolve its table arms: %+v", un)
	}
}

// TestTableArmModeRunsThroughArms is §2.2's rule for §2.6: a union of FIXED
// table arms leaves its holder fixed, and one VARIABLE arm makes it variable.
func TestTableArmModeRunsThroughArms(t *testing.T) {
	fixed := buildUnit(t, `package tx
fixed table Open { path string(16) }
union Body
{
    open Open
}
fixed table Msg { body Body }
`)
	if v := ir.VariableTables(fixed); v["Msg"] {
		t.Fatalf("a union of fixed table arms made its holder variable: %v", v)
	}
	variable := buildUnit(t, `package tx
table Chunk { next *Chunk }
fixed table Open { path string(16) }
union Body
{
    open  Open
    chunk Chunk
}
table Msg { body Body }
`)
	if v := ir.VariableTables(variable); !v["Msg"] || !v["Chunk"] || v["Open"] {
		t.Fatalf("a variable arm did not run the mode through the union: %v", v)
	}
}

// TestEveryScalarRidesInATable is the negative control of the refusal §11 no
// longer states: every scalar the TYPE wire carries is legal in a table body
// and in a type a table reaches, and each lands on the kind docs/SPEC-TABLES.md
// §3 gives it — the 128-bit integers under their own two kinds, and the
// fixed-point family under one kind per storage width and signedness, the raw
// scaled integer riding at the storage width.
func TestEveryScalarRidesInATable(t *testing.T) {
	u := buildUnit(t, "package tx\n"+
		"type Inner\n{\n    q fixed(2, 30) = 1.0 | min = -1, max = 1\n}\n"+
		"table Tab\n{\n"+
		"    a fixed(4, 4)      | min = -8, max = 7\n"+
		"    b fixed(16, 16)    | min = -180, max = 180\n"+
		"    c fixed(16, 48)    | min = -1000, max = 1000\n"+
		"    d fixed(112, 16)   | min = -1000000, max = 1000000\n"+
		"    e ufixed(4, 4)     | min = 0, max = 15\n"+
		"    f ufixed(16, 16)   | min = 0, max = 360\n"+
		"    g ufixed(48, 16)   | min = 0, max = 60000\n"+
		"    h ufixed(64, 64)   | min = 0, max = 1000\n"+
		"    i int128           | min = -1267650600228229401496703205376, max = 1267650600228229401496703205376\n"+
		"    j uint128\n"+
		"    k [3]fixed(8, 8)   | min = -1, max = 1\n"+
		"    l [..2]uint128\n"+
		"    m fixed(32, 32) = 2.5 | min = -4, max = 4\n"+
		"    n ufixed(64, 0)    | min = 0, max = 9223372036854775807\n"+
		"    inner Inner\n"+
		"}\n")
	want := map[string]int{
		"a": ir.TableKindFixed8, "b": ir.TableKindFixed32, "c": ir.TableKindFixed64, "d": ir.TableKindFixed128,
		"e": ir.TableKindUFixed8, "f": ir.TableKindUFixed32, "g": ir.TableKindUFixed64, "h": ir.TableKindUFixed128,
		"i": ir.TableKindI128, "j": ir.TableKindU128, "k": ir.TableKindFixed16, "l": ir.TableKindU128,
		"m": ir.TableKindFixed64, "n": ir.TableKindUFixed64,
	}
	for _, f := range u.Tables["Tab"].Fields {
		if k, ok := want[f.Name]; ok && ir.TableScalarKind(f) != k {
			t.Errorf("field %s rides under kind %d, the page gives it %d", f.Name, ir.TableScalarKind(f), k)
		}
		if ir.TableKindWide(ir.TableScalarKind(f)) && ir.TableKindWidth(ir.TableScalarKind(f))*8 != f.Type.Width {
			t.Errorf("field %s: kind width %d bytes against a %d-bit storage", f.Name, ir.TableKindWidth(ir.TableScalarKind(f)), f.Type.Width)
		}
	}
	lo, hi, ok := ir.TableRawRange(u.Tables["Tab"].Fields[1])
	if !ok || lo.String() != "-11796480" || hi.String() != "11796480" {
		t.Errorf("fixed(16, 16) [-180, 180] should clamp raw at ±11796480, got %v %v %v", lo, hi, ok)
	}
	if got := ir.TableWideFields(u); len(got) != 15 {
		t.Errorf("TableWideFields names %d fields, the unit declares 15: %v", len(got), got)
	}
	if u.Structs["Inner"].Fields[0].DefInt.String() != "1073741824" {
		t.Errorf("the fixed default is held RAW: %v", u.Structs["Inner"].Fields[0].DefInt)
	}
}

// TestPointerArraysAreLegal is §2.1's bounded spellings: `[N]*T` and `[..N]*T`
// are pointer slots per element, they make their holder variable-length, and
// their element rides under kind 17.
func TestPointerArraysAreLegal(t *testing.T) {
	u := buildUnit(t, `package tx
fixed table Node { x int32 }
table Tab
{
    kids  [..4]*Node
    pair  [2]*Node
}
`)
	tab := u.Tables["Tab"]
	if tab == nil || len(tab.Fields) != 2 {
		t.Fatalf("Tab did not resolve: %+v", tab)
	}
	for _, f := range tab.Fields {
		if !f.Type.Pointer || f.Array == ir.ArrayNone {
			t.Fatalf("%s: not an array of pointers: %+v", f.Name, f.Type)
		}
		if ir.TableFieldKind(f) != ir.TableKindArray || ir.TableElemKind(f) != ir.TableKindPointer {
			t.Fatalf("%s: kinds %d/%d, want 14/17", f.Name, ir.TableFieldKind(f), ir.TableElemKind(f))
		}
	}
	if v := ir.VariableTables(u); !v["Tab"] || v["Node"] {
		t.Fatalf("an array of pointers did not make its holder variable: %v", v)
	}
	if pieces := ir.FieldPieces(u, tab.Fields[1], 0); len(pieces) != 1 || pieces[0].Size != 16 {
		t.Fatalf("[2]*Node is two eight-byte slots, got %+v", pieces)
	}
}

// TestUnionArraysAreLegal is §2.6's bounded spellings: `[N]U` and `[..N]U`
// are a union slot per element under kind 14 with element kind 15, a holder
// of fixed arms stays fixed, a VARIABLE arm makes the holder variable through
// the array exactly as through a field, and the enum-keyed spelling `[E]U`
// stays a named follow-on.
func TestUnionArraysAreLegal(t *testing.T) {
	u := buildUnit(t, `package tx
type P { x int32 }
fixed table Node { y int32 }
union U
{
    p P
    n Node
}
fixed table Tab
{
    log  [..4]U
    undo [2]U
}
table Var { next *Node }
union V
{
    step Var
}
table Holder { history [..2]V }
`)
	tab := u.Tables["Tab"]
	if tab == nil || len(tab.Fields) != 2 {
		t.Fatalf("Tab did not resolve: %+v", tab)
	}
	for _, f := range tab.Fields {
		if f.Array == ir.ArrayNone {
			t.Fatalf("%s: not an array: %+v", f.Name, f.Type)
		}
		if ir.TableFieldKind(f) != ir.TableKindArray || ir.TableElemKind(f) != ir.TableKindUnion {
			t.Fatalf("%s: kinds %d/%d, want 14/15", f.Name, ir.TableFieldKind(f), ir.TableElemKind(f))
		}
	}
	if got := ir.TableUnionArrays(u); len(got) != 3 {
		t.Fatalf("TableUnionArrays names %d fields, the unit declares 3: %v", len(got), got)
	}
	v := ir.VariableTables(u)
	if v["Tab"] {
		t.Fatalf("an array of unions over fixed arms made its holder variable: %v", v)
	}
	if !v["Holder"] {
		t.Fatalf("a VARIABLE arm did not make the holder variable through the array: %v", v)
	}
}

// THE THREE RESERVED-ID REFUSALS, AND THE COLLISION REFUSALS BESIDE THEM
// (docs/SPEC-TABLES.md §3, §3.3, §5, §11). No declarable name hashes to either
// id the language holds back, the node table's 0xFFFFFFFFFFFFFFFF, the
// announcement's build version 0xFFFFFFFFFFFFFFFE or its vocabulary
// 0xFFFFFFFFFFFFFFFD, or to another name's id at sixty-four bits, so each control
// PLANTS THE COLLISION BELOW THE HASH — the compiler's test hook returns the
// colliding value for one named spelling and nothing for any other. Without the
// hook there is no input that could turn these refusals red, and a refusal no
// input can reach is a refusal nothing watches.
func TestTheIdRefusalsUnderAPlantedCollision(t *testing.T) {
	const reserved = uint64(0xFFFFFFFFFFFFFFFF)
	// the second id the language holds back: the ANNOUNCEMENT's build version
	// (docs/SPEC-TABLES.md §3.3), refused on exactly the node table's terms
	const reservedBuildVersion = uint64(0xFFFFFFFFFFFFFFFE)
	// and the third: the announcement's VOCABULARY (docs/SPEC-TABLES.md §3.3)
	const reservedVocabulary = uint64(0xFFFFFFFFFFFFFFFD)
	cases := []struct {
		name  string
		plant map[string]uint64
		src   string
		want  string
	}{
		{
			name:  "a field name that takes the reserved node-table id",
			plant: map[string]uint64{"head": reserved},
			src:   "package tx\ntable Tab { head int32 }\n",
			want:  "takes one of the three ids the language holds back",
		},
		{
			name:  "a `was` alias that takes the reserved node-table id",
			plant: map[string]uint64{"old_head": reserved},
			src:   "package tx\ntable Tab { head int32 | was = \"old_head\" }\n",
			want:  "takes one of the three ids the language holds back",
		},
		{
			name:  "a table name that takes the reserved node-table id",
			plant: map[string]uint64{"Tab": reserved},
			src:   "package tx\ntable Tab { x int32 }\n",
			want:  "takes one of the three ids the language holds back",
		},
		{
			name:  "a table's `was` alias that takes the reserved node-table id",
			plant: map[string]uint64{"old_tab": reserved},
			src:   "package tx\ntable Tab | was = \"old_tab\"\n{\n    x int32\n}\n",
			want:  "takes one of the three ids the language holds back",
		},
		{
			name:  "a field name that takes the reserved build-version id",
			plant: map[string]uint64{"head": reservedBuildVersion},
			src:   "package tx\ntable Tab { head int32 }\n",
			want:  "takes one of the three ids the language holds back",
		},
		{
			name:  "a `was` alias that takes the reserved build-version id",
			plant: map[string]uint64{"old_head": reservedBuildVersion},
			src:   "package tx\ntable Tab { head int32 | was = \"old_head\" }\n",
			want:  "takes one of the three ids the language holds back",
		},
		{
			name:  "a table name that takes the reserved build-version id",
			plant: map[string]uint64{"Tab": reservedBuildVersion},
			src:   "package tx\ntable Tab { x int32 }\n",
			want:  "takes one of the three ids the language holds back",
		},
		{
			name:  "a field name that takes the reserved vocabulary id",
			plant: map[string]uint64{"head": reservedVocabulary},
			src:   "package tx\ntable Tab { head int32 }\n",
			want:  "takes one of the three ids the language holds back",
		},
		{
			name:  "a `was` alias that takes the reserved vocabulary id",
			plant: map[string]uint64{"old_head": reservedVocabulary},
			src:   "package tx\ntable Tab { head int32 | was = \"old_head\" }\n",
			want:  "takes one of the three ids the language holds back",
		},
		{
			name:  "a table name that takes the reserved vocabulary id",
			plant: map[string]uint64{"Tab": reservedVocabulary},
			src:   "package tx\ntable Tab { x int32 }\n",
			want:  "takes one of the three ids the language holds back",
		},
		{
			name:  "two tables of one closure colliding on the type id",
			plant: map[string]uint64{"Tab": 0x0123456789abcdef, "Other": 0x0123456789abcdef},
			src:   "package tx\ntable Tab { x int32 }\ntable Other { y int32 }\n",
			want:  "collide on table-wire type id",
		},
		{
			name:  "two fields of one table colliding on the wire id",
			plant: map[string]uint64{"a": 0x0123456789abcdef, "b": 0x0123456789abcdef},
			src:   "package tx\ntable Tab {\n    a int32\n    b int32\n}\n",
			want:  "collide on table-wire id",
		},
		{
			name:  "two enum variants colliding on the wire id",
			plant: map[string]uint64{"A": 0x0123456789abcdef, "B": 0x0123456789abcdef},
			src:   "package tx\nenum E { A, B }\ntable Tab { e E }\n",
			want:  "collide on table-wire id",
		},
		{
			name:  "two union arms colliding on the wire id",
			plant: map[string]uint64{"one": 0x0123456789abcdef, "two": 0x0123456789abcdef},
			src:   "package tx\nunion U {\n    one int32\n    two float32\n}\ntable Tab { u U }\n",
			want:  "collide on table-wire id",
		},
		{
			name:  "an enum a closure reaches only as an array KEY",
			plant: map[string]uint64{"A": 0x0123456789abcdef, "B": 0x0123456789abcdef},
			src:   "package tx\nenum E { A, B }\ntable Tab { s [E]int32 }\n",
			want:  "collide on table-wire id",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plant := tc.plant
			ir.TableWireIdHook = func(name string) (uint64, bool) {
				v, ok := plant[name]
				return v, ok
			}
			t.Cleanup(func() { ir.TableWireIdHook = nil })
			errs := runUnit(t, map[string]string{"T.schema": tc.src})
			for _, e := range errs {
				if strings.Contains(e.Error(), tc.want) {
					return
				}
			}
			t.Fatalf("no diagnostic contains %q; got: %v", tc.want, errs)
		})
	}
	// the NEGATIVE CONTROL of the hook itself: with nothing planted, the same
	// sources compile, so what the rows above show is the refusal and not the
	// source
	for _, tc := range cases {
		errs := runUnit(t, map[string]string{"T.schema": tc.src})
		for _, e := range errs {
			if strings.Contains(e.Error(), tc.want) {
				t.Fatalf("%s: the refusal fired with nothing planted — the row proves the source, not the check", tc.name)
			}
		}
	}
}

// TestListQualificationBoundsTheElement: a bar attribute on a `[]T` qualifies
// the ELEMENT, exactly as it does on a `[..N]T` (docs/SPEC-TABLES.md §2.9,
// §11). The construct has no spelling for a count bound, and `max` is not
// one: it is the element's range, and the checker judges it on the bounded
// array's own terms.
func TestListQualificationBoundsTheElement(t *testing.T) {
	u := buildUnit(t, "package tx\ntable Tab { xs []int32 | min = 0, max = 4 }\n")
	f := u.Tables["Tab"].Fields[0]
	if !f.IsList() {
		t.Fatalf("xs is not an unbounded array: %+v", f.Array)
	}
	if !f.HasIntRange || f.IntMin.Int64() != 0 || f.IntMax.Int64() != 4 {
		t.Fatalf("the qualification did not bound the element: has=%v min=%v max=%v", f.HasIntRange, f.IntMin, f.IntMax)
	}
}

// TestWStringIsRefusedByName holds the language's one rule for wide text: there
// is none. Text in schema is `string`, which is UTF-8 on both wires (SPEC
// §4.12), and `wstring` is a reserved word that names no type. Every spelling
// of it, at every place a field type stands, is refused with the one
// diagnostic that names the fix, and the refusal is the only diagnostic the
// unit gets: the field reads on as the `string` the message names, so a
// wstring never cascades into errors about something else.
func TestWStringIsRefusedByName(t *testing.T) {
	const want = "wstring is not a schema type: text is string, which is UTF-8"
	cases := []struct {
		name string
		src  string
		fix  string
	}{
		{name: "a type field", src: "package tx\ntype T { w wstring(8) }\n", fix: "declare string(N)"},
		{name: "a table field", src: "package tx\ntable Root { w wstring(8) }\n", fix: "declare string(N)"},
		{name: "a union arm", src: "package tx\nunion U\n{\n    w wstring(8)\n}\ntable Root { u U }\n", fix: "declare string(N)"},
		{name: "a fixed array element", src: "package tx\ntype T { w [4]wstring(8) }\n", fix: "declare string(N)"},
		{name: "an unbounded list element", src: "package tx\ntable Root { w []wstring(8) }\n", fix: "declare string(N)"},
		{name: "a map value", src: "package tx\ntable Root { m map[uint32]wstring(8) }\n", fix: "declare string(N)"},
		{name: "a map key", src: "package tx\ntable Root { m map[wstring(8)]uint32 }\n", fix: "declare string(N)"},
		{name: "an optional", src: "package tx\ntable Root { w ?wstring(8) }\n", fix: "declare string(N)"},
		{name: "the blob spelling", src: "package tx\ntable Root { w *wstring }\n", fix: "declare *string"},
		{name: "the bare word", src: "package tx\ntable Root { w wstring }\n", fix: "declare string(N)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errs := runUnit(t, map[string]string{"T.schema": tc.src})
			if len(errs) != 1 {
				t.Fatalf("wstring was accepted or refused more than once: want exactly one diagnostic, got %d: %v", len(errs), errs)
			}
			got := errs[0].Error()
			if !strings.Contains(got, want) || !strings.Contains(got, tc.fix) {
				t.Fatalf("wstring was refused without its name: want %q and %q in %q", want, tc.fix, got)
			}
		})
	}
	// `wstring` stays a reserved word: it names no declaration either.
	errs := runUnit(t, map[string]string{"T.schema": "package tx\ntype wstring { x int32 }\n"})
	if len(errs) == 0 {
		t.Fatal("wstring was accepted as a declaration name")
	}
}

// TestPositionalKeyedArrayIsTheTableBodysRefusalAlone is §2.4's refusal and
// the half of it that stays legal, held as the pair they are. `[E.Max]T` is
// refused in a TABLE body, because an ordinal-indexed array is a positional
// vocabulary and a middle insert lands every later element one slot off with
// nothing on the wire that could say so. In a `type` body the same spelling is
// a plain array on the packet wire, where the protocol id moves with it, so it
// stays legal and this is the per-body question §2.2's mode derivation already
// made.
//
// SPEC §3.1's ONE EXCEPTION RESTS ON THIS. With the positional spelling
// refused here, an enum a table reaches rides by variant NAME at every site,
// so a variant inserted, removed or reordered moves no stored slot and the
// table wire reports it — which is what leaves `flags` as the only vocabulary
// the connect gate still has to hold.
func TestPositionalKeyedArrayIsTheTableBodysRefusalAlone(t *testing.T) {
	const inType = `package tx

enum ShipType { Fighter, Bomber }

type Cfg { hp uint16 }

type Loadout {
    ships [ShipType.Max]Cfg
}
`
	u := buildUnit(t, inType)
	if got := u.Structs["Loadout"].Fields[0].ArrayBound; got != 2 {
		t.Fatalf("[ShipType.Max]Cfg in a `type` body resolved a bound of %d, want 2 — the positional spelling is the type wire's and stays legal", got)
	}
	if !strings.Contains(ir.WireProjection(u), "enum ShipType") {
		t.Error("an enum a `type` body's [E.Max]T names is out of the projection — the extent decides what every element MEANS and a reorder would ship as a false match")
	}

	inTable := strings.Replace(inType, "type Loadout {", "table Loadout {", 1)
	errs := runUnit(t, map[string]string{"t.schema": inTable})
	if len(errs) == 0 {
		t.Fatal("[ShipType.Max]Cfg compiled in a table body — a variant inserted in the middle of ShipType would land every later element one slot off in every file already written, and no kind number can catch it")
	}
	var named bool
	for _, e := range errs {
		text := e.Error()
		if strings.Contains(text, "is refused in a table body") && strings.Contains(text, "ShipType") && strings.Contains(text, "spell it [ShipType]Cfg") {
			named = true
		}
	}
	if !named {
		t.Fatalf("no diagnostic names the field, the enum and the one-word fix; got: %v", errs)
	}

	// and the table form compiles, which is what the refusal points at
	keyed := strings.Replace(inTable, "[ShipType.Max]Cfg", "[ShipType]Cfg", 1)
	if errs := runUnit(t, map[string]string{"t.schema": keyed}); len(errs) > 0 {
		t.Fatalf("the table form [ShipType]Cfg did not compile: %v", errs)
	}
}

// TestEnumBoundProvenanceCorpus is §2.4's "HELD BY TEST: one diagnostics row a
// SHAPE, red first", read from the corpus rather than restated here.
//
// THE RULE FOLLOWS THE BOUND'S PROVENANCE AND NOT ITS SPELLING. `[E.Max]T`
// and `[N]T` under a `const N` that folds from it are one bound, so one file
// a shape stands in test/tables/enumbound and this test holds each to its
// answer: the refused shapes in a TABLE BODY and in a UNION ARM, and the
// controls that hold the other edge. An enum has no Count (SPEC §4.2), so the
// corpus files that spell E.Count stop at that refusal, which their rows pin.
// A row is red if the unit compiles, or if the diagnostic stops naming the
// field, the enum, the constant the field spells, and `[E]T` as the fix.
//
// The corpus is read rather than inlined because the same files are what
// `check-enum-bound-negative-control` runs the compiler over: a shape stated
// in one place is a shape that cannot drift between the two.
func TestEnumBoundProvenanceCorpus(t *testing.T) {
	// want is every substring the diagnostic must carry; an empty want is a
	// CONTROL, which must compile clean.
	cases := []struct {
		file string
		want []string
	}{
		// THE BOUND'S OWN SHAPES, IN A TABLE BODY
		{file: "BodyMax.schema", want: []string{
			"table Fleet: field ships", "[ShipType.Max]int32 is refused in a table body",
			"spell it [ShipType]int32"}},
		// E.Count is not an expression at all (SPEC §4.2, the 2026-09-13
		// ruling): the corpus file stops at the enum reference before the
		// bound provenance walk can run, so its row pins that refusal.
		{file: "BodyCount.schema", want: []string{
			"enum ShipType has no Count", "write ShipType.Max"}},
		{file: "BodyConstMax.schema", want: []string{
			"table Fleet: field ships", "[SlotCount]int32 is refused in a table body",
			"the bound SlotCount folds from ShipType.Max", "spell it [ShipType]int32"}},
		{file: "BodyConstCount.schema", want: []string{
			"enum ShipType has no Count", "write ShipType.Max"}},
		{file: "BodyFolded.schema", want: []string{
			"table Fleet: field ships", "[SlotCount]int32 is refused in a table body",
			"the bound SlotCount folds from ShipType.Max", "spell it [ShipType]int32"}},

		// THE UNION ARM'S SHAPE, in every spelling the bound has: the
		// diagnostic names the ARM as well, and the table that reaches the
		// union beside it.
		{file: "ArmMax.schema", want: []string{
			"union Payload: arm ships", "[ShipType.Max]int32 is refused in a union arm",
			"table Fleet's field payload reaches Payload", "spell it [ShipType]int32"}},
		{file: "ArmCount.schema", want: []string{
			"enum ShipType has no Count", "write ShipType.Max"}},
		{file: "ArmConstMax.schema", want: []string{
			"union Payload: arm ships", "[SlotCount]int32 is refused in a union arm",
			"the bound SlotCount folds from ShipType.Max",
			"table Fleet's field payload reaches Payload", "spell it [ShipType]int32"}},
		{file: "ArmConstCount.schema", want: []string{
			"enum ShipType has no Count", "write ShipType.Max"}},
		{file: "ArmFolded.schema", want: []string{
			"enum ShipType has no Count", "write ShipType.Max"}},

		// THE CONTROLS HOLD THE OTHER EDGE (§2.4): the packet wire is
		// untouched, a bound that folds from no enum stands wherever it is
		// spelled, and the `type`-held positional array keeps the spelling.
		// It compiles. TestTypeHeldEnumExtentArrayStaysPositional pins the
		// wire: kind 14, not kind 16. An enum has no Count
		// (SPEC §4.2), so the packet control spells the fold through Max alone.
		{file: "ControlPacket.schema"},
		{file: "ControlPlain.schema"},
		{file: "ControlTypeHeld.schema"},
	}

	dir := filepath.Join("..", "..", "test", "tables", "enumbound")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("the enum-bound corpus: %v", err)
	}
	onDisk := map[string]bool{}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".schema") {
			onDisk[e.Name()] = true
		}
	}
	for _, tc := range cases {
		if !onDisk[tc.file] {
			t.Errorf("%s: the corpus file is gone, and a shape with no unit is a shape nothing holds", tc.file)
			continue
		}
		delete(onDisk, tc.file)
		src, err := os.ReadFile(filepath.Join(dir, tc.file))
		if err != nil {
			t.Errorf("%s: %v", tc.file, err)
			continue
		}
		errs := runUnit(t, map[string]string{tc.file: string(src)})
		if len(tc.want) == 0 {
			if len(errs) > 0 {
				t.Errorf("%s is a CONTROL and it did not compile: %v", tc.file, errs)
			}
			continue
		}
		if len(errs) == 0 {
			t.Errorf("%s compiled in a table closure, and a variant inserted in the middle of ShipType would land every later element one slot off in every file already written, with nothing on the wire that could say so", tc.file)
			continue
		}
		joined := ""
		for _, e := range errs {
			joined += e.Error() + "\n"
		}
		for _, want := range tc.want {
			if !strings.Contains(joined, want) {
				t.Errorf("%s: no diagnostic says %q; got:\n%s", tc.file, want, joined)
			}
		}
	}
	for name := range onDisk {
		t.Errorf("%s is in the corpus and no row holds it, so nothing says what its answer is", name)
	}
}

// TestTypeHeldEnumExtentArrayStaysPositional is Appendix A's three
// units. A positional enum-folded bound inside a type a table reaches
// compiles and stays kind 14. The name-keyed spelling in that same place
// is kind 16. The positional bound in a table body is refused.
func TestTypeHeldEnumExtentArrayStaysPositional(t *testing.T) {
	const positional = `package appendix_positional

enum E { A, B }

type Inner
{
    slot [E.Max]uint8
}

table T
{
    body Inner
}
`
	const keyed = `package appendix_keyed

enum E { A, B }

type Inner
{
    slot [E]uint8
}

table T
{
    body Inner
}
`
	const refused = `package appendix_refused

enum E { A, B }

table T
{
    slot [E.Max]uint8
}
`

	pos := buildUnit(t, positional)
	body := pos.Tables["T"].Fields[0]
	if ir.TableFieldKind(body) != ir.TableKindTable {
		t.Fatalf("the reached type rides as kind %d, want kind 13", ir.TableFieldKind(body))
	}
	slot := pos.Structs["Inner"].Fields[0]
	if slot.Array != ir.ArrayFixed || slot.ArrayBound != 2 || slot.KeyEnum != "" {
		t.Fatalf("positional type-held array resolved as array=%v bound=%d key=%q, want a fixed bound of 2 and no key enum", slot.Array, slot.ArrayBound, slot.KeyEnum)
	}
	if got := ir.TableFieldKind(slot); got != ir.TableKindArray {
		t.Fatalf("positional type-held array rides as kind %d, want kind 14", got)
	}

	key := buildUnit(t, keyed)
	kslot := key.Structs["Inner"].Fields[0]
	if kslot.Array != ir.ArrayFixed || kslot.ArrayBound != 2 || kslot.KeyEnum != "E" {
		t.Fatalf("name-keyed type-held array resolved as array=%v bound=%d key=%q, want key enum E and a bound of 2", kslot.Array, kslot.ArrayBound, kslot.KeyEnum)
	}
	if got := ir.TableFieldKind(kslot); got != ir.TableKindKeyed {
		t.Fatalf("name-keyed type-held array rides as kind %d, want kind 16", got)
	}

	errs := runUnit(t, map[string]string{"refused.schema": refused})
	if len(errs) == 0 {
		t.Fatal("[E.Max]uint8 compiled in a table body")
	}
	joined := ""
	for _, e := range errs {
		joined += e.Error() + "\n"
	}
	for _, want := range []string{
		"table T: field slot",
		"[E.Max]uint8 is refused in a table body",
		"spell it [E]uint8",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("refusal missing %q; got:\n%s", want, joined)
		}
	}
}

func TestEmptyEnumKeyedArrayRefused(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		want string
	}{
		{
			name: "variable table keyed by empty enum",
			src:  "package px\nenum E {}\ntable T { x [E]int32 }\n",
			want: "field x: [E] keys an array by an empty enum",
		},
		{
			name: "fixed table keyed by empty enum",
			src:  "package px\nenum E {}\nfixed table T { x [E]int32 }\n",
			want: "field x: [E] keys an array by an empty enum",
		},
		{
			name: "type body keyed by empty enum",
			src:  "package px\nenum E {}\ntype S { x [E]int32 }\n",
			want: "field x: [E] keys an array by an empty enum",
		},
		{
			name: "scalar and positional array of empty enum stay valid",
			src:  "package px\nenum E {}\ntable T { e E\n es [4]E\n el []E }\n",
			want: "",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			errs := runUnit(t, map[string]string{"A.schema": tc.src})
			if tc.want == "" {
				if len(errs) > 0 {
					t.Fatalf("control failed to compile: %v", errs)
				}
				return
			}
			if len(errs) == 0 {
				t.Fatalf("expected refusal containing %q, got nil", tc.want)
			}
			var joined strings.Builder
			for _, e := range errs {
				joined.WriteString(e.Error())
				joined.WriteByte('\n')
			}
			if !strings.Contains(joined.String(), tc.want) {
				t.Fatalf("expected %q in:\n%s", tc.want, joined.String())
			}
		})
	}
}
