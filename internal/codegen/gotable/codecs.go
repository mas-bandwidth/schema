// TABLE-wire storage, codec and descriptor emission for Go (docs/SPEC-TABLES.md),
// following internal/codegen/cpptable, the reference. Readers restore declared
// defaults then overlay, skip unknown ids, skip kind mismatches, clamp
// out-of-range values, and count every event.
package gotable

import (
	"fmt"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/mas-bandwidth/schema/v3/internal/goname"
	"github.com/mas-bandwidth/schema/v3/ir"
)

// goFieldType maps a field type to its Go storage spelling, mirroring the
// packet emitter's conventions so closure structs from <Base>.go and table
// structs from this file read as one family.
func goFieldType(t ir.FieldType) string {
	switch t.Kind {
	case ir.TInt, ir.TFixed:
		if t.Width == 128 {
			if t.Signed {
				return "serialize.Int128"
			}
			return "serialize.Uint128"
		}
		if t.Signed {
			return fmt.Sprintf("int%d", t.Width)
		}
		return fmt.Sprintf("uint%d", t.Width)
	case ir.TBits:
		if t.Width <= 32 {
			return "uint32"
		}
		return "uint64"
	case ir.TBool:
		return "bool"
	case ir.TFloat32:
		return "float32"
	case ir.TFloat64:
		return "float64"
	case ir.TNamed:
		return t.Name
	}
	return "/* ? */"
}

// formatFloat64 / formatFloat32 render float literals at the storage type's
// own precision, so the emitted clamp bounds and defaults are exactly the
// values the runtime compares against.
func formatFloat64(v float64) string {
	s := strconv.FormatFloat(v, 'g', -1, 64)
	if !strings.ContainsAny(s, ".eE") {
		s += ".0"
	}
	return s
}

func formatFloat32(v float64) string {
	s := strconv.FormatFloat(v, 'g', -1, 32)
	if !strings.ContainsAny(s, ".eE") {
		s += ".0"
	}
	return s
}

// goIntLit renders an integer literal. Go's untyped constants convert at the
// use site, so the only value needing care is the one with no literal form:
// int64's minimum, whose token would be a positive literal negated.
func goIntLit(v *big.Int, signed bool, widthBytes int) string {
	s := v.String()
	if widthBytes < 8 || !signed {
		return s
	}
	if s == "-9223372036854775808" {
		return "(-9223372036854775807 - 1)"
	}
	return s
}

// tableStorageRange is the inclusive range an integer storage of the given
// width can hold.
func tableStorageRange(signed bool, bits int) (*big.Int, *big.Int) {
	one := big.NewInt(1)
	if signed {
		hi := new(big.Int).Lsh(one, uint(bits-1))
		return new(big.Int).Neg(hi), new(big.Int).Sub(hi, one)
	}
	return big.NewInt(0), new(big.Int).Sub(new(big.Int).Lsh(one, uint(bits)), one)
}

// tableClampEnds answers which ends of a declared min/max range a stored value
// can actually cross. A bound sitting ON the storage width's limit is a
// comparison no stored value can satisfy, and the emitter drops it — the same
// "this check cannot fire" test the bits(N) width bound applies when N is the
// storage width.
func tableClampEnds(f *ir.Field, widthBytes int) (low, high bool) {
	signed := ir.TableKindSigned(ir.TableScalarKind(f))
	lo, hi := tableStorageRange(signed, widthBytes*8)
	rlo, rhi, ok := ir.TableRawRange(f)
	if !ok {
		return false, false
	}
	return rlo.Cmp(lo) > 0, rhi.Cmp(hi) < 0
}

// fieldDefaultExpr renders the Go expression a field's default compares
// against on the write side (elision) — identical values to the reader's
// prefill, so measure, save and load agree.
func fieldDefaultExpr(f *ir.Field) string {
	switch f.Type.Kind {
	case ir.TBool:
		if f.HasDefault && f.DefBool {
			return "true"
		}
		return "false"
	case ir.TFloat32:
		if f.HasDefault && !f.HasFloatRange && f.DefFloat == 0 && math.Signbit(f.DefFloat) {
			// a declared -0 default (docs/SPEC-TABLES.md §3.3, "-0 IS A VALUE,
			// AND IT RIDES", for a plain float; a compressed float's -0 is +0): Go
			// folds the constant -0.0 to +0, so the plain default
			// is spelled as an expression that keeps the sign bit
			return "float32(math.Copysign(0, -1))"
		}
		if f.HasDefault {
			return formatFloat32(f.DefFloat)
		}
		return "0.0"
	case ir.TFloat64:
		if f.HasDefault && !f.HasFloatRange && f.DefFloat == 0 && math.Signbit(f.DefFloat) {
			return "math.Copysign(0, -1)" // a declared -0 default (§3.3), as for float32
		}
		if f.HasDefault {
			return formatFloat64(f.DefFloat)
		}
		return "0.0"
	case ir.TInt, ir.TBits, ir.TFixed:
		if f.Type.Width == 128 {
			v := f.DefInt
			if v == nil {
				v = new(big.Int)
			}
			return wideLiteral(v, f.Type.Signed)
		}
		if f.HasDefault && f.DefInt != nil {
			signed := (f.Type.Kind == ir.TInt || f.Type.Kind == ir.TFixed) && f.Type.Signed
			width := 4
			if f.Type.Width > 32 {
				width = 8
			}
			return goIntLit(f.DefInt, signed, width)
		}
		return "0"
	case ir.TNamed:
		switch f.Type.Ref.(type) {
		case *ir.Enum:
			if f.HasDefault && f.DefVariant != "" {
				return f.Type.Name + f.DefVariant
			}
			return f.Type.Name + "None"
		case *ir.Flags:
			if f.HasDefault && f.DefInt != nil {
				return f.DefInt.String()
			}
			return "0"
		}
	}
	return "0"
}

// member is a field's Go storage member name — the exported mapping the packet
// emitter uses, so one field is spelled one way across a unit.
func member(f *ir.Field) string { return goname.Member(f.Name) }

// enumRef returns the enum a field's values come from, or nil.
func enumRef(f *ir.Field) *ir.Enum {
	if f.Type.Kind != ir.TNamed {
		return nil
	}
	e, _ := f.Type.Ref.(*ir.Enum)
	return e
}

// enumHasDeprecated reports whether any variant of e carries `| deprecated`
// (docs/SPEC-TABLES.md §2.15). A reader landing such a variant yields the
// field's default and a writer refuses it, so the emitted code pays for the
// rule only in an enum that carries one.
func enumHasDeprecated(e *ir.Enum) bool {
	if e == nil {
		return false
	}
	for i := range e.Variants {
		if variantDeprecatedIndex(e, i) {
			return true
		}
	}
	return false
}

// variantDeprecatedIndex reads one variant's marker from the IR's variant tags,
// which are parallel to Variants (docs/SPEC-TABLES.md §2.15).
func variantDeprecatedIndex(e *ir.Enum, i int) bool {
	if i < 0 || i >= len(e.VariantTags) {
		return false
	}
	return slices.Contains(e.VariantTags[i], "deprecated")
}

// enumDefaultOrdinal is the ordinal a deprecated variant lands on: the FIELD's
// declared default, and the ELEMENT default (0, None) for an element of an
// array, a list, a map or a keyed array (docs/SPEC-TABLES.md §2.15).
func enumDefaultOrdinal(f *ir.Field, e *ir.Enum) uint64 {
	if f.Array != ir.ArrayNone || f.KeyEnum != "" || f.IsList() || f.IsMap() {
		return 0
	}
	if f.HasDefault && f.DefVariant != "" {
		for i, v := range e.Variants {
			if v == f.DefVariant {
				return uint64(i + 1)
			}
		}
	}
	return 0
}

// isStructRef reports a named reference whose Go storage is a generated struct.
func isStructRef(t ir.FieldType) bool {
	if t.Kind != ir.TNamed {
		return false
	}
	_, ok := t.Ref.(*ir.Struct)
	return ok
}

// isUnionRef reports a named reference to a union.
func isUnionRef(t ir.FieldType) bool {
	if t.Kind != ir.TNamed {
		return false
	}
	_, ok := t.Ref.(*ir.Union)
	return ok
}

// keyedExtent renders a keyed array's extent the way the storage spells it:
// the key enum's own Max constant and no other number (docs/SPEC-TABLES.md §2.4).
func keyedExtent(f *ir.Field) string { return f.KeyEnum + "Max" }

// keyedLoopBound is the same extent as a plain int, for the codecs' slot
// loops: the generated Max constant is TYPED (it is a value of the key enum),
// and Go compares an int index against an int.
func keyedLoopBound(f *ir.Field) string { return "int(" + f.KeyEnum + "Max)" }

// ---- storage (table declarations only; closure types come from <Base>.go) ----

func (g *tableGen) emitTableStruct(st *ir.Struct) {
	if g.regional {
		g.tf("type %s = %sRow\n", st.Name, st.Name)
		return
	}
	g.tf("%s", ir.DocComment(st.Doc, "", "//"))
	g.tf("// %s — TABLE-wire storage: exported fields, every buffer inside the value,\n", st.Name)
	g.tf("// declared defaults restored by %sReset (docs/SPEC-TABLES.md).\n", st.Name)
	g.tf("type %s struct {\n", st.Name)
	prevGuard := ""
	for _, f := range st.Fields {
		if f.Guard != prevGuard {
			if f.Guard != "" {
				g.tf("\n\t// %s — guarded fields stay off the wire when the guard says so;\n", f.Guard)
				g.tf("\t// a read's restored defaults stand in for the untaken side\n")
			} else {
				g.tf("\n")
			}
			prevGuard = f.Guard
		}
		g.tf("%s", ir.DocComment(f.Doc, "\t", "//"))
		g.emitTableStorageField(f)
	}
	g.tf("}\n\n")
}

func (g *tableGen) emitTableStorageField(f *ir.Field) {
	name := member(f)
	typ := goFieldType(f.Type)
	switch {
	case f.Type.TextUnbounded():
		// UNBOUNDED TEXT (docs/SPEC-TABLES.md §2.13.1): one slot naming a blob record
		g.tf("\t%s TableRef // string: unbounded text, a blob record (docs/SPEC-TABLES.md §2.13.1)\n", name)
	case f.Type.Kind == ir.TString:
		g.tf("\t%s [%d]byte // string(%s): max length, used length beside it\n",
			name, f.Type.Size, ir.RenderExpr(f.Type.SizeExpr))
		g.tf("\t%sLength int32\n", name)
	case f.Type.Kind == ir.TBytes:
		g.tf("\t%s [%d]byte // bytes(%s): fixed buffer, used length beside it\n",
			name, f.Type.Size, ir.RenderExpr(f.Type.SizeExpr))
		g.tf("\t%sLength int32\n", name)
	case f.KeyEnum != "":
		// ONE SLOT PER NAMED VARIANT, the key k at index k-1: nothing is
		// stored for None, and TableKeyed is the only place the shift appears.
		// Every named slot exists, so there is no count companion, and the
		// extent comes from the key enum and from nowhere else (§2.4).
		g.tf("\t%s [%s]%s // [%s]: one slot per named variant, keyed by the value\n",
			name, keyedExtent(f), typ, f.KeyEnum)
	case f.Array == ir.ArrayFixed:
		g.tf("\t%s [%d]%s\n", name, f.ArrayBound, typ)
	case f.Array == ir.ArrayCounted:
		g.tf("\t%s [%d]%s // used count beside it; count in [0, %d]\n", name, f.ArrayBound, typ, f.ArrayBound)
		g.tf("\t%sCount int32\n", name)
	default:
		g.tf("\t%s %s\n", name, typ)
	}
	if f.Type.Optional {
		// `?T` — the value plus its presence bool, and nothing else: the
		// holder stays a fixed-size struct (docs/SPEC-TABLES.md §2.3). PRESENCE,
		// not content, decides whether the field rides.
		g.tf("\t%sPresent bool // ?%s: absent until set\n", name, tableFieldTypeName(f))
	}
}

// arrayBase renders the indexable storage of any array field. In Go a keyed
// array's storage IS the plain array (§2.4), so this is the member name and
// the two spellings coincide — stated rather than assumed, because the C++ and
// C# ports each have a `.slots` / `.Slots` step here.
func arrayBase(access string, f *ir.Field) string { return access + member(f) }

// ---- enum identity on the table wire (docs/SPEC-TABLES.md §5) ----

// emitEnumIdentity emits one enum's value <-> table-wire id pair, emitted by
// the file that DECLARES the enum, once per unit.
//
// They are METHODS on the enum's own type, not free functions: Go has no
// overloading, so a free pair would have to mint a per-enum spelling — a
// unit-level name §11 does not claim — while a method claims nothing at
// package scope (the rule §11 already gives every language whose accessors are
// members). TableEnumValue takes a POINTER receiver and assigns, which is C#'s
// `out` parameter in Go's spelling.
func (g *tableGen) emitEnumIdentity(e *ir.Enum) {
	g.pf("// TableEnumID: %s on the TABLE wire rides as the 64-bit hash of its VARIANT\n", e.Name)
	g.pf("// NAME, so a variant may be added anywhere, removed, or reordered and old\n")
	g.pf("// data still reads (docs/SPEC-TABLES.md §5). None uses reference zero; hash zero remains a valid named id.\n")
	g.pf("// The bool is false when no variant names this value: no wire identity.\n")
	g.pf("func (value %s) TableEnumID() (uint64, bool) {\n", e.Name)
	g.pf("\tswitch value {\n")
	g.pf("\tcase %sNone:\n\t\treturn 0, true\n", e.Name)
	for i, v := range e.Variants {
		g.pf("\tcase %s%s:\n\t\treturn 0x%04x, true\n", e.Name, v, ir.TableWireId(e.VariantWireName(i)))
	}
	g.pf("\t}\n\treturn 0, false // no variant names this value: no wire identity\n}\n\n")

	g.pf("// TableEnumValue resolves a table-wire variant id to a %s, in place.\n", e.Name)
	g.pf("// The bool is false for an id this build cannot name; the value is left at\n")
	g.pf("// None, which is what an unknown variant reads as (docs/SPEC-TABLES.md §5).\n")
	g.pf("func (value *%s) TableEnumValue(id uint64) bool {\n", e.Name)
	g.pf("\tswitch id {\n")

	for i, v := range e.Variants {
		g.pf("\tcase 0x%04x:\n\t\t*value = %s%s\n\t\treturn true\n", ir.TableWireId(e.VariantWireName(i)), e.Name, v)
	}
	g.pf("\t}\n\t*value = %sNone\n\treturn false // an id this build cannot name\n}\n\n", e.Name)
	if enumHasDeprecated(e) {
		g.pf("// TableEnumDeprecated reports whether value names a variant marked `| deprecated`\n")
		g.pf("// (docs/SPEC-TABLES.md §2.15). A reader lands the field's default for it, and a\n")
		g.pf("// strict writer refuses it; the constant itself stays for source compatibility.\n")
		g.pf("func (value %s) TableEnumDeprecated() bool {\n\tswitch value {\n", e.Name)
		for i, v := range e.Variants {
			if variantDeprecatedIndex(e, i) {
				g.pf("\tcase %s%s:\n\t\treturn true\n", e.Name, v)
			}
		}
		g.pf("\t}\n\treturn false\n}\n\n")
	}
}

// ---- guards ----

// tableGuardExprs composes each guarded field's branch condition against the
// Go storage members ("value.Active && !value.HasTarget").
func tableGuardExprs(st *ir.Struct) map[string]string {
	return guardWalk(st, true)
}

// tableGuardStrings is the schema-facing twin for the reflection descriptors
// ("at_rest", "!at_rest", "active && has_target").
func tableGuardStrings(st *ir.Struct) map[string]string {
	return guardWalk(st, false)
}

func guardWalk(st *ir.Struct, gostyle bool) map[string]string {
	name := func(cond string) string {
		if gostyle {
			return "value." + goname.Member(cond)
		}
		return cond
	}
	guards := map[string]string{}
	var walk func(items []ir.Item, cond string)
	walk = func(items []ir.Item, cond string) {
		for _, item := range items {
			switch item := item.(type) {
			case *ir.FieldItem:
				if cond != "" {
					guards[item.F.Name] = cond
				}
			case *ir.Branch:
				pos, neg := name(item.Cond), "!"+name(item.Cond)
				if item.Neg {
					pos, neg = neg, pos
				}
				and := func(a, b string) string {
					if a == "" {
						return b
					}
					return a + " && " + b
				}
				walk(item.Then, and(cond, pos))
				walk(item.Else, and(cond, neg))
			}
		}
	}
	walk(st.Items, "")
	return guards
}

// ---- reset: the reader's prefill ----

// emitTableReset restores a value's declared defaults IN PLACE — the Go twin
// of the C++ reader's placement-new prefill, and in place on purpose: reusing
// the caller's storage is what keeps the read path free of allocation.
func (g *tableGen) emitTableReset(st *ir.Struct) {
	g.pf("// %sReset restores %s's declared defaults in place, reusing the storage\n", st.Name, st.Name)
	g.pf("// the value already holds. The reader calls it before overlaying.\n")
	g.pf("func %sReset(value *%s) {\n", st.Name, g.storageName(st.Name))
	if len(st.Fields) == 0 {
		g.pf("\t_ = value // empty type: presence is the payload\n")
	}
	for _, f := range st.Fields {
		g.emitTableResetField(f)
		if f.Type.Optional {
			g.pf("\tvalue.%sPresent = false\n", member(f))
		}
	}
	g.pf("}\n\n")
}

func (g *tableGen) emitTableResetField(f *ir.Field) {
	name := member(f)
	switch {
	case f.IsMap():
		g.pf("value.%s=TableMap[%s]{}\n", name, containerElementType(g.unit, f))
	case f.IsList():
		g.pf("value.%s=TableList[%s]{}\n", name, containerElementType(g.unit, f))
	case f.Type.Pointer:
		if f.Array != ir.ArrayNone {
			g.pf("clear(value.%s[:])\n", name)
			if f.Array == ir.ArrayCounted {
				g.pf("value.%sCount=%d\n", name, f.BornCount())
			}
		} else {
			g.pf("value.%s=0\n", name)
		}

	case f.Type.TextUnbounded():
		g.pf("value.%s=0\n", name)
	case f.Type.Kind == ir.TString, f.Type.Kind == ir.TBytes:
		g.pf("\tclear(value.%s[:])\n", name)
		g.pf("\tvalue.%sLength = %d\n", name, len(f.DefBytes))
		if len(f.DefBytes) > 0 {
			g.pf("\tcopy(value.%s[:], %q)\n", name, string(f.DefBytes))
		}
	case f.Array != ir.ArrayNone && isStructRef(f.Type):
		base := arrayBase("value.", f)
		g.pf("\tfor i := range %s {\n\t\t%sReset(&%s[i])\n\t}\n", base, f.Type.Name, base)
		if f.Array == ir.ArrayCounted {
			g.pf("\tvalue.%sCount = %d\n", name, f.BornCount())
		}
	case f.Array != ir.ArrayNone && isUnionRef(f.Type):
		base := arrayBase("value.", f)
		un := f.Type.Ref.(*ir.Union)
		g.pf("\tfor i := range %s {\n", base)
		g.emitUnionValueReset(base+"[i]", un)
		g.pf("\t}\n")
		if f.Array == ir.ArrayCounted {
			g.pf("\tvalue.%sCount = %d\n", name, f.BornCount())
		}
	case f.Array != ir.ArrayNone:
		// a scalar element's array zeroes whatever the field's own default
		// says — the same rule the C++ ` = {}` and the C# Array.Clear state
		g.pf("\tclear(%s[:])\n", arrayBase("value.", f))
		if f.Array == ir.ArrayCounted {
			g.pf("\tvalue.%sCount = %d\n", name, f.BornCount())
		}
	default:
		if un, isUnion := f.Type.Ref.(*ir.Union); isUnion && f.Type.Kind == ir.TNamed {
			g.emitUnionValueReset("value."+name, un)
			return
		}
		if isStructRef(f.Type) {
			g.pf("\t%sReset(&value.%s)\n", f.Type.Name, name)
			return
		}
		g.pf("\tvalue.%s = %s\n", name, fieldDefaultExpr(f))
	}
}

func (g *tableGen) emitUnionValueReset(expr string, un *ir.Union) {
	if g.regional && g.viewPacket == nil {
		size, _, _, offset := ir.UnionLayout(g.unit, un)
		if size > offset {
			g.pf("\tclear((%s).schema_payload[:])\n", expr)
		}
		for _, v := range un.Variants {
			if v.Void() {
				continue
			}
			f := *v.F
			f.Name = "value"
			g.pf("\t{\n\t\tvalue := (%s).%s()\n", expr, member(&ir.Field{Name: v.Name}))
			g.emitTableResetField(&f)
			g.pf("\t}\n")
		}
		g.pf("\t(%s).Type = 0\n", expr)
		return
	}
	g.pf("\t{\n\t\tvalue := &(%s)\n", expr)
	for _, v := range un.Variants {
		if v.Void() {
			continue
		}
		f := *v.F
		f.Name = v.Name
		g.emitTableResetField(&f)
	}
	g.pf("\t\tvalue.Type = %sTypeNone\n\t}\n", un.Name)
}

// ---- reflection descriptors ----

// tableFieldTypeName renders a field's schema-facing type name for the
// descriptor ("float32", "bits(9)", "Grade", "GunnerSettings").
func tableFieldTypeName(f *ir.Field) string {
	switch f.Type.Kind {
	case ir.TBool:
		return "bool"
	case ir.TInt:
		if f.Type.Timestamp {
			return "timestamp"
		}
		prefix := "int"
		if !f.Type.Signed {
			prefix = "uint"
		}
		return fmt.Sprintf("%s%d", prefix, f.Type.Width)
	case ir.TBits:
		return fmt.Sprintf("bits(%d)", f.Type.Width)
	case ir.TFloat32:
		return "float32"
	case ir.TFloat64:
		return "float64"
	case ir.TFixed:
		return ir.FieldTypeSpelling(f)
	case ir.TString:
		return "string"
	case ir.TBytes:
		return "bytes"
	case ir.TNamed:
		return f.Type.DeclaredName() // the schema name, never the Go escape (SPEC.md §4.6)
	}
	return "?"
}

// unionArmFunc renders a descriptor closure over a union's tag values: 0 is
// the empty arm, [1, N] the declared arms in tag order.
func unionArmFunc(un *ir.Union, result string, arm func(ir.UnionVariant) string, unknown, none string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "func(v uint64) %s {\nswitch v {\ncase 0:\nreturn %s\n", result, none)
	for i, v := range un.Variants {
		fmt.Fprintf(&b, "case %d:\nreturn %s\n", i+1, arm(v))
	}
	fmt.Fprintf(&b, "}\nreturn %s\n}", unknown)
	return b.String()
}

func bigToDouble(v *big.Int) string {
	f, _ := new(big.Float).SetInt(v).Float64()
	return formatFloat64(f)
}

// emitTableDescriptor emits <X>TableFields, <X>TableInfo and <X>TableType() —
// the reflection descriptor as CONSTANT-INITIALISED package data.
//
// A field's nested-table column is a FUNCTION returning the descriptor rather
// than its address, and that is not a taste: Go refuses an initialization
// cycle among package-level variables, and a table naming another table that
// names it back — through a union arm, or simply through declaration order —
// is exactly such a cycle. Behind a function the graph is expressible, the
// whole surface stays immutable, and it is readable from any goroutine at any
// time with no synchronisation.
func (g *tableGen) emitTableDescriptor(st *ir.Struct) {
	guards := tableGuardStrings(st)
	g.needsUnsafe()
	if len(st.Fields) == 0 {
		g.emitTagsStatic(tagsName(st.Name, ""), st.Tags)
		g.pf("// %sTableInfo is %s's reflection descriptor (docs/SPEC-TABLES.md §8).\n", st.Name, st.Name)
		g.pf("var %sTableInfo TableTypeInfo\nfunc init() { %sTableInfo = TableTypeInfo{Name: %q, Size: uint32(unsafe.Sizeof(%s{})), NumFields: 0, Reset: func(storage unsafe.Pointer) { %sReset((*%s)(storage)) }, %s} }\n\n",
			st.Name, st.Name, st.DeclaredName(), g.storageName(st.Name), st.Name, g.storageName(st.Name), annotationColumns(st.Doc, st.Tags, tagsName(st.Name, ""))+g.typeCodecColumns(st))
		g.pf("// %sTableType returns %s's reflection descriptor.\n", st.Name, st.Name)
		g.pf("func %sTableType() *TableTypeInfo { return &%sTableInfo }\n\n", st.Name, st.Name)
		return
	}
	// the TAG lists (docs/SPEC-TABLES.md §8.1), one slice per tagged field and
	// one for a tagged declaration, named from the descriptor row as the field
	// table itself is
	for _, f := range st.Fields {
		g.emitTagsStatic(tagsName(st.Name, member(f)), f.Tags)
	}
	g.emitTagsStatic(tagsName(st.Name, ""), st.Tags)
	g.pf("// %sTableFields is %s's per-field reflection data (docs/SPEC-TABLES.md §8).\n", st.Name, st.Name)
	g.pf("var %sTableFields = []TableFieldInfo{\n", st.Name)
	for _, f := range st.Fields {
		g.emitTableFieldDescriptor(st, f, guards[f.Name])
	}
	g.pf("}\n\n")
	g.pf("// %sTableInfo is %s's reflection descriptor (docs/SPEC-TABLES.md §8).\n", st.Name, st.Name)
	g.pf("var %sTableInfo TableTypeInfo\nfunc init() { %sTableInfo = TableTypeInfo{Name: %q, Size: uint32(unsafe.Sizeof(%s{})), NumFields: %d, Fields: %sTableFields, Reset: func(storage unsafe.Pointer) { %sReset((*%s)(storage)) }, %s} }\n\n",
		st.Name, st.Name, st.DeclaredName(), g.storageName(st.Name), len(st.Fields), st.Name, st.Name, g.storageName(st.Name),
		jsonArrayColumn(st)+annotationColumns(st.Doc, st.Tags, tagsName(st.Name, ""))+g.typeCodecColumns(st))
	if g.surfaces.Message && g.messageCarries(st) {
		g.into(&g.message, func() { g.emitMessageDescriptorInit(st) })
	}
	g.pf("// %sTableType returns %s's reflection descriptor.\n", st.Name, st.Name)
	g.pf("func %sTableType() *TableTypeInfo { return &%sTableInfo }\n\n", st.Name, st.Name)
}

// tagsName names one tag list's package-level slice from the descriptor row it
// belongs to, exactly as that row's own field table and descriptor are named:
// a declaration's list carries the type's name alone, a field's carries the
// type's and the field's member spelling (docs/SPEC-TABLES.md §8.1).
//
// "Table" sits BETWEEN the two halves. A package-level name has to be unique,
// and concatenating the halves directly gives table Ship's field config and
// table ShipConfig the same name, which is a package that does not compile.
func tagsName(owner, member string) string { return owner + "Table" + member + "Tags" }

// emitTagsStatic emits one tag list as a package-level slice of string
// literals (docs/SPEC-TABLES.md §8.1), and nothing at all for an item with no
// tags: absence is 0 and a nil list in the row, never a per-row empty slice.
// The elements are constants, so the slice is this build's static data and the
// walk that reads it allocates nothing.
func (g *tableGen) emitTagsStatic(name string, tags []string) {
	if len(tags) == 0 {
		return
	}
	g.pf("var %s = []string{%s}\n", name, ir.QuotedTags(tags))
}

// annotationColumns renders a row's Doc, NumTags and Tags columns: the shared
// empty doc and a nil list where the item carries none. Go gives a string no
// address identity, so the shared empty doc is shared in the EMITTED TEXT.
// Every unannotated row names TableDocNone rather than carrying an inline ""
// of its own.
func annotationColumns(doc string, tags []string, name string) string {
	docColumn := "TableDocNone"
	if doc != "" {
		docColumn = ir.QuoteDoc(doc)
	}
	list := "nil"
	if len(tags) > 0 {
		list = name
	}
	return fmt.Sprintf("Doc: %s, NumTags: %d, Tags: %s", docColumn, len(tags), list)
}

func (g *tableGen) emitTableFieldDescriptor(st *ir.Struct, f *ir.Field, guard string) {
	name := member(f)
	id := ir.TableFieldWireId(f)
	kind := ir.TableWireScalarKind(f)
	if f.Type.Kind == ir.TBytes && !f.Type.Pointer {
		kind = tkU8
	}
	isArray := f.IsMap() || f.Array != ir.ArrayNone || (f.Type.Kind == ir.TBytes && !f.Type.Pointer) || f.KeyEnum != ""
	counted := f.Array == ir.ArrayCounted || !f.Type.Pointer && !f.Type.TextUnbounded() && (f.Type.Kind == ir.TBytes || f.Type.Kind == ir.TString)

	// the count column, spelled the way the storage spells its own extent: a
	// keyed array DERIVES it from the key enum, so nothing outside the array
	// names its size (docs/SPEC-TABLES.md §2.4, §8.1)
	bound := "0"
	switch {
	case f.KeyEnum != "":
		bound = "int32(" + keyedExtent(f) + ")"
	case f.Array != ir.ArrayNone:
		bound = strconv.FormatInt(f.ArrayBound, 10)
	case f.Type.Kind == ir.TBytes, f.Type.Kind == ir.TString:
		bound = strconv.FormatInt(f.Type.Size, 10)
	}
	minimum := "0"
	if f.Array == ir.ArrayCounted {
		minimum = strconv.FormatInt(f.ArrayMin, 10)
	}

	elemSize := fmt.Sprintf("uint32(unsafe.Sizeof(%s{}.%s))", g.storageName(st.Name), name)
	if isArray && !f.IsList() && !f.IsMap() {
		elemSize = fmt.Sprintf("uint32(unsafe.Sizeof(%s{}.%s[0]))", g.storageName(st.Name), name)
	}

	offset := fmt.Sprintf("uint32(unsafe.Offsetof(%s{}.%s))", g.storageName(st.Name), name)
	countOffset := "0xffffffff"
	if counted {
		companion := name + "Count"
		if f.Type.Kind == ir.TBytes || f.Type.Kind == ir.TString {
			companion = name + "Length"
		}
		countOffset = fmt.Sprintf("uint32(unsafe.Offsetof(%s{}.%s))", g.storageName(st.Name), companion)
	}
	presentOffset := "0xffffffff"
	if f.Type.Optional {
		presentOffset = fmt.Sprintf("uint32(unsafe.Offsetof(%s{}.%sPresent))", g.storageName(st.Name), name)
	}

	if g.armOffset != nil {
		pieces := ir.FieldPieces(g.unit, f, *g.armOffset)
		offset = fmt.Sprint(pieces[0].Offset)
		elemSize = fmt.Sprint(pieces[0].Size)
		if isArray && f.ArrayBound > 0 {
			elemSize = fmt.Sprint(pieces[0].Size / f.ArrayBound)
		}
		if f.Type.Kind == ir.TBytes && !f.Type.Pointer {
			elemSize = "1"
		}
		if counted {
			countOffset = fmt.Sprint(pieces[1].Offset)
		}
		if f.Type.Optional {
			presentOffset = fmt.Sprint(pieces[len(pieces)-1].Offset)
		}
	}
	if f.IsList() || f.IsMap() {
		elemSize = fmt.Sprintf("uint32(unsafe.Sizeof(*(*%s)(nil)))", containerElementType(g.unit, f))
		counted = true
		// no declared bound: ArrayBound 0, and the UnboundedContainer column
		// below is the tell (docs/SPEC-TABLES.md §8.1)
		bound = "0"
		countOffset = "(" + offset + ")+8"
	}
	if f.IsMap() {
		kind = tkTable
	}
	table := "nil"
	if isStructRef(f.Type) {
		table = fmt.Sprintf("%sTableType", f.Type.Name)
		if g.viewPacket != nil {
			table = fmt.Sprintf("func()*TableTypeInfo{return &tableViewPacketTypes[%d]}", g.viewPacket[f.Type.Name])
		}
	} else if f.IsMap() {
		table = f.MapEntry.Name + "TableType"
	}

	hasRange := "false"
	rangeMin, rangeMax := "0.0", "0.0"
	rangeIntMin, rangeIntMax := "0", "0"
	rangeUintMin, rangeUintMax := "0", "0"
	if f.Type.Kind == ir.TBits && !f.HasIntRange {
		// bits(N) declares its range by its WIDTH: [0, 2^N - 1]. The codec has
		// always clamped a read to it (docs/SPEC-TABLES.md §4); carrying it here is
		// what lets a generic walker apply the same bound without re-deriving
		// it from the type name.
		max := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(f.Type.Width)), big.NewInt(1))
		hasRange = "true"
		rangeMin, rangeMax = "0.0", bigToDouble(max)
		rangeUintMin, rangeUintMax = "0", max.String()
	}
	if f.HasIntRange {
		hasRange = "true"
		rangeMin, rangeMax = bigToDouble(f.IntMin), bigToDouble(f.IntMax)
		// an integer field carries its EXACT range beside the float64 pair
		// (docs/SPEC-TABLES.md §8.1): signed kinds as two int64s, unsigned as
		// two uint64s
		if f.Type.Signed {
			rangeIntMin, rangeIntMax = f.IntMin.String(), f.IntMax.String()
		} else {
			rangeUintMin, rangeUintMax = f.IntMin.String(), f.IntMax.String()
		}
	} else if f.HasFloatRange {
		hasRange = "true"
		rangeMin, rangeMax = formatFloat64(f.FMin), formatFloat64(f.FMax)
	}

	// the VOCABULARY columns: an enum's values, a union's arms and a flags
	// field's BITS are each a named set indexed by [0, EnumMax]. An enum's and
	// a union's names carry the table-wire id they ride under; a flags variant
	// has none, and that missing id is what tells the two apart at runtime
	// (docs/SPEC-TABLES.md §4, §5, §8).
	enumMax := "-1"
	enumName := "nil"
	variantId := "nil"
	enumDefault := "0"
	enumDeprecated := "nil"
	arms := "nil"
	// the closures name their parameter schema_v: a plain v would hide an enum
	// named v, which the closure converts to (SPEC §4.6, Generator-name
	// safety), and schema check refuses the schema_ prefix on every declaration
	switch ref := f.Type.Ref.(type) {
	case *ir.Enum:
		if f.Type.Kind == ir.TNamed {
			enumMax = fmt.Sprintf("%d", ref.Max)
			enumName = fmt.Sprintf("func(schema_v uint64) string { return EnumName%s(%s(schema_v)) }", f.Type.Name, f.Type.Name)
			variantId = fmt.Sprintf("func(schema_v uint64) uint64 { id, _ := %s(schema_v).TableEnumID(); return id }", f.Type.Name)
			if enumHasDeprecated(ref) {
				// docs/SPEC-TABLES.md §2.15: a deprecated variant reads as the
				// field's default (the element default for an element).
				enumDefault = fmt.Sprintf("%d", enumDefaultOrdinal(f, ref))
				enumDeprecated = fmt.Sprintf("func(schema_v uint64) bool { return %s(schema_v).TableEnumDeprecated() }", f.Type.Name)
			}
		}
	case *ir.Flags:
		if f.Type.Kind == ir.TNamed {
			// a flags mask is the wire's one POSITIONAL vocabulary
			// (docs/SPEC-TABLES.md §4): its variants are BIT POSITIONS, so the
			// descriptor names bits, and there is no variant id.
			enumMax = fmt.Sprintf("%d", len(ref.Variants)-1)
			enumName = fmt.Sprintf("func(schema_v uint64) string { return FlagName%s(int(schema_v)) }", f.Type.Name)
		}
	case *ir.Union:
		if f.Type.Kind == ir.TNamed {
			enumMax = fmt.Sprintf("%d", len(ref.Variants))
			enumName = unionArmFunc(ref, "string", func(v ir.UnionVariant) string {
				return fmt.Sprintf("%q", v.Name)
			}, `"???"`, `"None"`)
			variantId = unionArmFunc(ref, "uint64", func(v ir.UnionVariant) string {
				return fmt.Sprintf("0x%04x", ir.TableWireId(v.WireName()))
			}, "0", "0")
			arms = g.unionArmsFunc(ref)
		}
	}

	keyTypeName, keyName, keyId := `""`, "nil", "nil"
	if f.KeyEnum != "" {
		keyTypeName = fmt.Sprintf("%q", f.KeyEnum)
		keyName = fmt.Sprintf("func(schema_v uint64) string { return EnumName%s(%s(schema_v)) }", f.KeyEnum, f.KeyEnum)
		keyId = fmt.Sprintf("func(schema_v uint64) uint64 { id, _ := %s(schema_v).TableEnumID(); return id }", f.KeyEnum)
	}

	json := ir.TableFieldJsonKey(f)
	if g.viewNoIds {
		id = 0
		json = ""
		// Every id column the view carries is keyed on the VOCABULARY, not on
		// the field's owner (docs/SPEC-TABLES.md §8.2): a vocabulary a table
		// closure reaches keeps its checked ids even when the field holding it
		// is on a type no closure reaches, and one no closure reaches answers 0.
		reached := ir.TableClosureVocabulary(g.unit)
		if variantId != "nil" && !reached[f.Type.Name] {
			variantId = "func(uint64)uint64{return 0}"
		}
		if keyId != "nil" && !reached[f.KeyEnum] {
			keyId = "func(uint64)uint64{return 0}"
		}
	}
	g.pf("\t{Name: %q, Json: %q, TypeName: %q, DeclaredTypeName:%q, Id: 0x%04x, Kind: %d, IsArray: %v, Counted: %v, Optional: %v,\n",
		f.Name, json, tableFieldTypeName(f), ir.TableTypeSpelling(f), id, kind, isArray, counted, f.Type.Optional)
	g.pf("\t\tArrayMin: %s, ArrayBound: %s, Offset: %s, ElemSize: %s, CountOffset: %s, PresentOffset: %s,\n",
		minimum, bound, offset, elemSize, countOffset, presentOffset)
	if g.viewPacket == nil {
		g.emitCookFieldColumns(st, f)
	}
	// the EXACT integer-range pair (docs/SPEC-TABLES.md §8.1) rides only a
	// field with an integer range, so a field that has none emits the same
	// descriptor row as before
	exact := ""
	// the EXACT int64/uint64 pair rides only a kind whose narrow JSON path reads
	// it — int8..int64, uint8..uint64 and bits (docs/SPEC-TABLES.md §8.1).
	// The wide kinds (18–29: int128, uint128 and the fixed-point family) clamp
	// via WideRange and their bounds may not fit 64 bits, so they emit no pair.
	if (f.HasIntRange || f.Type.Kind == ir.TBits) && !ir.TableKindWide(kind) {
		if f.Type.Signed {
			exact = fmt.Sprintf(", RangeIntMin: %s, RangeIntMax: %s", rangeIntMin, rangeIntMax)
		} else {
			exact = fmt.Sprintf(", RangeUintMin: %s, RangeUintMax: %s", rangeUintMin, rangeUintMax)
		}
	}
	if unitHasFloat(g.unit) {
		g.pf("\t\tHasRange: %s, RangeMin: %s, RangeMax: %s%s, EnumMax: %s,\n", hasRange, rangeMin, rangeMax, exact, enumMax)
	} else {
		g.pf("\t\tHasRange: %s%s, EnumMax: %s,\n", hasRange, exact, enumMax)
	}
	if f.IsTextList() {
		// a TEXT LIST (docs/SPEC-TABLES.md §2.13): 1 for string(M) elements, 2 for ?string(M)
		g.pf("TextList:%d,\n", textListCode(f))
		if f.TextTotal > 0 {
			// its total (§2.13): the JSON walk holds it, and names the field
			g.pf("TextTotal:%d,TextTotalOf:%q,\n", f.TextTotal, f.TextListElem().MapEntryOf)
		}
	}
	if f.Type.TextUnbounded() {
		// UNBOUNDED TEXT (docs/SPEC-TABLES.md §2.13.1): the slot names a blob record
		g.pf("Unbounded:true,\n")
	}
	if f.IsList() {
		_, align := ir.ListElementLayout(g.unit, f)
		g.pf("List:true,ElemAlign:%d,\n", align)
	} else if f.IsMap() {
		g.pf("Map:true,ElemAlign:%d,\n", ir.RecordLayout(g.unit, f.MapEntry).Align)
	}
	if f.IsList() || f.IsMap() {
		// a CONTAINER WITH NO DECLARED BOUND (docs/SPEC-TABLES.md §8.1): the one
		// tell, beside ArrayBound 0; not the §2.13.1 Unbounded (text) column
		g.pf("UnboundedContainer:true,\n")
	}
	g.pf("\t\tFracBits:%d, Pointer:%v, TargetId:0x%016x,\n", f.Type.FracBits, f.Type.Pointer, pointerTargetId(f))
	if ir.TableKindWide(kind) {
		if lo, hi, ok := ir.TableRawRange(f); ok {
			l0, l1 := wideLanes(lo)
			h0, h1 := wideLanes(hi)
			g.pf("WideRange:true, WideMin:[2]uint64{%s,%s}, WideMax:[2]uint64{%s,%s},\n", l0, l1, h0, h1)
		}
	}

	g.pf("\t\tEnumName: %s,\n\t\tVariantID: %s,\n", enumName, variantId)
	g.pf("\t\tEnumDefault: %s, EnumDeprecated: %s,\n", enumDefault, enumDeprecated)
	g.pf("\t\tKeyTypeName: %s, KeyName: %s, KeyID: %s,\n", keyTypeName, keyName, keyId)
	g.pf("\t\tArms: %s,\n", arms)
	g.pf("\t\tGuard: %q, Table: %s,\n", guard, table)
	if g.viewPacket != nil {
		g.pf("\t\t%s},\n", viewAnnotation(f.Doc, f.Tags))
	} else {
		g.pf("\t\t%s},\n", annotationColumns(f.Doc, f.Tags, tagsName(st.Name, name)))
	}
}

// unionArmsFunc renders a union field's Arms column: a closure over ONE SLOT of
// the unit's single arms table, so a walk that asks a union for its shape pays
// a load rather than an allocation. Rebuilding the table per call is what a
// naive spelling does, and the soak sees it immediately: ten objects per ToJSON
// of an instance carrying five unions.
//
// The table is ONE package-level slice for the whole unit rather than one
// variable per union field, and that is a §11 fact rather than a taste: a name
// derived from a DECLARATION's own spelling is a name a declaration can
// collide with, and the checker has no machinery for a prefix-and-name
// product. One fixed name is one claim.
//
// The slots are filled in an init() rather than in the slice's own initializer,
// for the reason the cook's descriptors already carry: Go refuses an
// initialization cycle among package-level variables, an arm's Table column
// names a descriptor, and a descriptor can name the union back.
func (g *tableGen) unionArmsFunc(un *ir.Union) string {
	if g.viewPacket != nil {
		return fmt.Sprintf("func() *TableUnionInfo { return &tableViewPacketUnions[%d] }", g.viewUnions[un.Name])
	}
	return fmt.Sprintf("func() *TableUnionInfo { return &tableUnionArms[%d] }", g.unionArmSlot[un.Name])
}

// emitUnionArms fills immutable descriptor slots after package initialization.
func (g *tableGen) emitUnionArms() {
	var unions []*ir.Union
	for _, d := range g.file.Decls {
		if un, ok := d.(*ir.Union); ok {
			if _, used := g.unionArmSlot[un.Name]; used {
				unions = append(unions, un)
			}
		}
	}
	for _, un := range g.file.TableUnions {
		if _, used := g.unionArmSlot[un.Name]; used {
			unions = append(unions, un)
		}
	}
	if len(unions) == 0 {
		return
	}
	for _, un := range unions {
		for _, v := range un.Variants {
			if !v.Void() {
				g.emitTagsStatic(tagsName(un.Name, ir.GoExportName(v.Name)), v.F.Tags)
			}
		}
	}
	g.pf("func init() {\n")
	for _, un := range unions {
		if g.regional {
			g.emitRegionUnionDescriptor(un)
			continue
		}
		_, _, cookTag, _ := ir.UnionLayout(g.unit, un)
		g.pf("tableUnionArms[%d] = TableUnionInfo{CookTagSize:%d, TagOffset:uint32(unsafe.Offsetof(%s{}.Type)), TagSize:uint32(unsafe.Sizeof(%s{}.Type)), Arms: []TableUnionArmInfo{{Void:true},\n", g.unionArmSlot[un.Name], cookTag, un.Name, un.Name)
		for _, v := range un.Variants {
			if v.Void() {
				g.pf("{Void:true},\n")
				continue
			}
			f := *v.F
			f.Name = v.Name
			table := "nil"
			if v.Body() {
				table = v.Type + "TableType"
			}
			g.pf("{Offset:uint32(unsafe.Offsetof(%s{}.%s)), Table:%s, Reset:func(storage unsafe.Pointer) { value := (*%s)(storage);\n", un.Name, member(&f), table, un.Name)
			g.emitTableResetField(&f)
			g.pf("}, Field: TableFieldInfo")
			// Field emits a composite's trailing comma, which is also the final
			// member of the enclosing arm descriptor.
			g.emitTableFieldDescriptor(&ir.Struct{Name: un.Name}, &f, "")
			g.pf("},\n")
		}
		g.pf("}}\n")
	}
	g.pf("}\n")
}

// scalarBound is one declared bound of a scalar: cond is the Go condition that
// is true when the value is OUTSIDE it, and set is the value a READER clamps
// it to. A WRITER holds the same bound by refusing instead
// (docs/FIXED-FORM-ALGORITHM.md §3.1, docs/USAGE.md "Writes are the caller's
// responsibility"): the read side and the write side are generated from this
// one list, so they cannot drift apart.
type scalarBound struct{ cond, set string }

// scalarRangeBounds is a field's declared min and max over its Go storage
// expression expr: a float's range, an integer's range with the ends the
// storage width could never violate dropped (tableClampEnds). It is empty
// for a scalar with no range.
func scalarRangeBounds(f *ir.Field, expr string) []scalarBound {
	switch {
	case f.Type.Kind == ir.TFloat32 && f.HasFloatRange:
		lo, hi := formatFloat32(f.FMin), formatFloat32(f.FMax)
		return []scalarBound{{expr + " != " + expr, lo}, {expr + " < " + lo, lo}, {expr + " > " + hi, hi}}
	case f.Type.Kind == ir.TFloat64 && f.HasFloatRange:
		lo, hi := formatFloat64(f.FMin), formatFloat64(f.FMax)
		return []scalarBound{{expr + " != " + expr, lo}, {expr + " < " + lo, lo}, {expr + " > " + hi, hi}}
	case f.Type.Kind == ir.TNamed:
		return nil
	}
	rlo, rhi, ok := ir.TableRawRange(f)
	if !ok {
		return nil
	}
	width := int(ir.TableFixedStorageBytes(f.Type))
	signed := ir.TableKindSigned(ir.TableScalarKind(f))
	low, high := tableClampEnds(f, width)
	var out []scalarBound
	if width == 16 {
		lo, hi := wideLiteral(rlo, signed), wideLiteral(rhi, signed)
		if low {
			out = append(out, scalarBound{expr + ".Cmp(" + lo + ") < 0", lo})
		}
		if high {
			out = append(out, scalarBound{expr + ".Cmp(" + hi + ") > 0", hi})
		}
		return out
	}
	lo, hi := goIntLit(rlo, signed, width), goIntLit(rhi, signed, width)
	if low {
		out = append(out, scalarBound{expr + " < " + lo, lo})
	}
	if high {
		out = append(out, scalarBound{expr + " > " + hi, hi})
	}
	return out
}

// scalarWidthBound is a bits(N) field's own width: the Go storage is the next
// integer up, and a value with a bit set past N is a value the declaration
// cannot hold.
func scalarWidthBound(f *ir.Field, expr string) (scalarBound, bool) {
	if f.Type.Kind != ir.TBits || int64(f.Type.Width) >= 8*ir.TableFixedStorageBytes(f.Type) {
		return scalarBound{}, false
	}
	maxv := (uint64(1) << f.Type.Width) - 1
	return scalarBound{fmt.Sprintf("%s > %d", expr, maxv), fmt.Sprint(maxv)}, true
}

// writeBoundViolation is the Go expression that is true when a scalar's value
// is outside its declared min/max or its bits(N) width, or is a plain float
// that is not finite, and "" when nothing bounds it. A writer refuses a value
// for which it is true; it never clamps.
func writeBoundViolation(f *ir.Field, expr string) string {
	var parts []string
	if b, ok := plainFloatFinite(f, expr); ok {
		parts = append(parts, b)
	}
	for _, b := range scalarRangeBounds(f, expr) {
		parts = append(parts, b.cond)
	}
	if b, ok := scalarWidthBound(f, expr); ok {
		parts = append(parts, b.cond)
	}
	return strings.Join(parts, " || ")
}

// fileWriteBoundViolation is writeBoundViolation for a FILE writer, which also
// holds a flags mask to W (flagsWidthBound). The message writer holds a mask
// to W on its own: the mask rides at W bits there, and a wider one runs over.
func fileWriteBoundViolation(f *ir.Field, expr string) string {
	viol := writeBoundViolation(f, expr)
	if b, ok := flagsWidthBound(f, expr); ok {
		if viol != "" {
			return viol + " || " + b
		}
		return b
	}
	return viol
}

// flagsWidthBound is a flags mask's width rule (docs/SPEC-TABLES.md §4, A TABLE
// LOAD HOLDS A MASK TO ITS WIDTH): the condition true for a mask with a bit at
// or above W, the declaration's wire width (the variant count, or K under
// `| max = K`). A read refuses such a mask out_of_range and a file writer
// refuses it, so a writer never writes a mask its own reader refuses. W of 64
// holds every mask, and nothing is emitted.
func flagsWidthBound(f *ir.Field, expr string) (string, bool) {
	if f.Type.Kind != ir.TNamed || f.Type.Pointer {
		return "", false
	}
	fl, ok := f.Type.Ref.(*ir.Flags)
	if !ok || fl.WireBits >= 64 {
		return "", false
	}
	return fmt.Sprintf("%s>>%d != 0", expr, fl.WireBits), true
}

// emitWidthRead holds a read value to its WIDTH: a bits(N) value past 2^N-1,
// and, the read's half of flagsWidthBound, A MASK BIT AT OR
// ABOVE THE READER'S W REFUSES THE LOAD out_of_range (docs/SPEC-TABLES.md §4,
// A TABLE LOAD HOLDS A MASK TO ITS WIDTH). Flags append at the end, so old
// data never carries one, and an old reader does not read new data. Every
// widened kind is held the same; a wire kind no wider than W cannot carry one,
// and nothing is emitted. v is the value the read just took.
func (g *tableGen) emitWidthRead(f *ir.Field, wireKind, ind, onBad string) {
	if f.Type.Kind == ir.TBits && f.Type.Width < 64 {
		max := uint64(1)<<f.Type.Width - 1
		g.pf("%s\tif v > %d { %s }\n", ind, max, refuse("TableRefuseOutOfRange", g.floatOwner(f), onBad))
	}
	cond, ok := flagsWidthBound(f, "v")
	if !ok || knownKindWidth(wireKind) > 0 && f.Type.Ref.(*ir.Flags).WireBits >= 8*knownKindWidth(wireKind) {
		return
	}
	g.pf("%s\tif %s { %s }\n", ind, cond, refuse("TableRefuseOutOfRange", g.floatOwner(f), onBad))
}

// plainFloatFinite is the WRITE-SIDE finite rule for a float with no declared
// range (docs/SPEC-TABLES.md §3.3; Glenn, 2026-10-27, "same rule as packets"):
// the condition that is true for a NaN or an infinity, which no form carries.
// x-x is NaN for both and zero for every finite x, so one subtraction and one
// compare answer it. A compressed float needs no clause of its own: its range
// test already refuses both (scalarRangeBounds).
func plainFloatFinite(f *ir.Field, expr string) (string, bool) {
	if f.HasFloatRange || f.Type.Kind != ir.TFloat32 && f.Type.Kind != ir.TFloat64 {
		return "", false
	}
	return expr + "-" + expr + " != 0", true
}
