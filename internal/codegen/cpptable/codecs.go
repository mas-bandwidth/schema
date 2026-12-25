// TABLE-wire storage, codec and descriptor emission (docs/SPEC-TABLES.md).
// Readers prefill declared defaults then overlay, skip unknown ids, skip
// kind mismatches, clamp out-of-range values, and count every event.
package cpptable

import (
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// cppFieldType maps a field type to its C++ storage spelling, mirroring the
// packet emitter's conventions so closure types from <Base>.h and table
// structs from this header read as one family. The bool reports a
// self-initializing type (a generated struct or union needs no initializer).
func (g *tableGen) cppFieldType(t ir.FieldType) (string, bool) {
	switch t.Kind {
	case ir.TInt, ir.TFixed:
		// a fixed field's storage is the RAW scaled integer of exactly I+F
		// bits in the type's own signedness (SPEC.md §4.3); at 128 bits both
		// families are serialize's pair — native __int128 where the compiler
		// has it, the emulated two-lane struct where it does not — which the
		// packet header already brought in
		if t.Width == 128 {
			if t.Signed {
				return "serialize::int128_t", false
			}
			return "serialize::uint128_t", false
		}
		if t.Signed {
			return fmt.Sprintf("int%d_t", t.Width), false
		}
		return fmt.Sprintf("uint%d_t", t.Width), false
	case ir.TBits:
		if t.Width <= 32 {
			return "uint32_t", false
		}
		return "uint64_t", false
	case ir.TBool:
		return "bool", false
	case ir.TFloat32:
		return "float", false
	case ir.TFloat64:
		return "double", false
	case ir.TNamed:
		g.noteRef(t.Name)
		if _, isUnion := t.Ref.(*ir.Union); isUnion {
			return t.Name, true
		}
		st, isStruct := t.Ref.(*ir.Struct)
		if isStruct && st.CppNative != "" && g.unit.DeclFile[t.Name] != g.file.Base {
			// native type mapping (SPEC §4.2): storage speaks the hand type
			// deriving from the generated basis — same layout, so the
			// relocatability asserts and descriptor offsets still hold
			g.nativeIncludes[st.CppInclude] = true
			return "::" + st.CppNative, true
		}
		return t.Name, isStruct
	}
	return "/* ? */", false
}

// tableIntLit renders an integer literal safely at 64-bit width: unsigned
// values past INT64_MAX need ull, and INT64_MIN has no single-literal form.
func tableIntLit(v *big.Int, signed bool, widthBytes int) string {
	if widthBytes == 16 {
		return tableWideLit(v, signed)
	}
	s := v.String()
	if widthBytes < 8 {
		return s
	}
	if !signed {
		return s + "ull"
	}
	if s == "-9223372036854775808" {
		return "( -9223372036854775807ll - 1 )"
	}
	return s + "ll"
}

// wideLanes is a 128-bit value's two's-complement halves, low lane first —
// the form the descriptors' exact ranges and the composed literals share.
func wideLanes(v *big.Int) (lo, hi *big.Int) {
	u := new(big.Int).Set(v)
	if u.Sign() < 0 {
		u.Add(u, new(big.Int).Lsh(big.NewInt(1), 128))
	}
	mask := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 64), big.NewInt(1))
	return new(big.Int).And(u, mask), new(big.Int).Rsh(u, 64)
}

// tableWideLit renders a 128-bit constant the way the packet emitter does:
// C++ has no 128-bit literal, so the value composes from its two lanes in the
// unsigned domain, exact for native and emulated storage alike, and a signed
// value is the bit-preserving conversion of that.
func tableWideLit(v *big.Int, signed bool) string {
	lo, hi := wideLanes(v)
	composed := fmt.Sprintf("( ( serialize::uint128_t( %sull ) << 64 ) | serialize::uint128_t( %sull ) )", hi, lo)
	if signed {
		return "serialize::int128_t" + composed
	}
	return composed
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

// tableClampEnds answers which ends of a declared min/max range a read can
// actually clamp at. The decode local is the wire kind's own width, so a
// bound sitting ON that width's limit is a comparison no decoded value can
// satisfy and the emitter drops it — the same "this check cannot fire" test
// the bits(N) width clamp already applies when N is the storage width.
// docs/SPEC-TABLES.md §4's semantics are untouched: an elided end is one
// that could never have out_of_range or counted. It is also a build error to keep
// it, and the two compilers split the halves: gcc reds `decoded_v < 0ull`
// (-Wtype-limits) and clang reds `decoded_v < -128`
// (-Wtautological-type-limit-compare), neither catching the other's
// (issue #342, `make tables-clamp-limits`).
func tableClampEnds(f *ir.Field, widthBytes int) (low, high bool) {
	signed := ir.TableKindSigned(ir.TableScalarKind(f))
	lo, hi := tableStorageRange(signed, widthBytes*8)
	rlo, rhi, ok := ir.TableRawRange(f)
	if !ok {
		return false, false
	}
	return rlo.Cmp(lo) > 0, rhi.Cmp(hi) < 0
}

// fieldDiffers is the default-elision test: the C++ condition that is true
// when `expr` differs from the field's default and so rides. A PLAIN float
// compares BIT PATTERNS, not values (docs/SPEC-TABLES.md §3.3): under !=, -0
// equals +0 and would be elided and read back as +0. A compressed float keeps
// !=, because its -0 IS +0 by §3.3's compressed-float rule, and so does every
// other kind. The Go oracle is internal/codegen/gotable's elideDiffers.
func (g *tableGen) fieldDiffers(f *ir.Field, expr string) string {
	if !f.HasFloatRange && !f.Type.Pointer {
		switch f.Type.Kind {
		case ir.TFloat32:
			return fmt.Sprintf("table_float_to_bits( %s ) != table_float_to_bits( %s )", expr, g.fieldDefaultExpr(f))
		case ir.TFloat64:
			return fmt.Sprintf("table_double_to_bits( %s ) != table_double_to_bits( %s )", expr, g.fieldDefaultExpr(f))
		}
	}
	if g.floatDefaultOrdered(f) {
		// the same truth table as !=, a NaN included (it differs), spelled
		// with the ordered comparisons: clang reds a float != against a
		// literal that is not exact (-Wfloat-equal), and 0.7f is not
		d := g.fieldDefaultExpr(f)
		return fmt.Sprintf("!( %s >= %s && %s <= %s )", expr, d, expr, d)
	}
	return fmt.Sprintf("%s != %s", expr, g.fieldDefaultExpr(f))
}

// floatDefaultOrdered is whether a field's default test is spelled with the
// ordered comparisons: a compressed float whose default is not zero. Zero is
// an exact literal and keeps the != every other kind has.
func (g *tableGen) floatDefaultOrdered(f *ir.Field) bool {
	if !f.HasFloatRange || f.Type.Pointer {
		return false
	}
	if f.Type.Kind != ir.TFloat32 && f.Type.Kind != ir.TFloat64 {
		return false
	}
	d := g.fieldDefaultExpr(f)
	return d != "0.0f" && d != "0.0"
}

// storedFloatBits names the function whose bits a float store writes: a
// COMPRESSED float's (a declared range) is TableStoredFloatBits, which writes
// +0 for its -0 (docs/SPEC-TABLES.md §3.3; docs/rulings.json
// fixed-compressed-negzero), and a plain float's is `plain`, the bits as held,
// so its -0 rides bit-exact. Every writer — variable, fixed, message, cook —
// spells its float store through here.
func storedFloatBits(f *ir.Field, plain string) string {
	if f.HasFloatRange {
		return "TableStoredFloatBits"
	}
	return plain
}

// fieldIsDefault is fieldDiffers' complement, spelled as an equality: the
// condition under which a slot elides.
func (g *tableGen) fieldIsDefault(f *ir.Field, expr string) string {
	if g.floatDefaultOrdered(f) {
		d := g.fieldDefaultExpr(f)
		return fmt.Sprintf("( %s >= %s && %s <= %s )", expr, d, expr, d)
	}
	return strings.Replace(g.fieldDiffers(f, expr), " != ", " == ", 1)
}

func enumDefaultWireId(f *ir.Field) uint64 {
	if !f.HasDefault || f.DefVariant == "" {
		return 0
	}
	e := f.Type.Ref.(*ir.Enum)
	for i, v := range e.Variants {
		if v == f.DefVariant {
			return ir.TableWireId(e.VariantWireName(i))
		}
	}
	return 0
}

// fieldDefaultExpr renders the C++ expression a field's default compares
// against on the write side (elision) — identical literals to the NSDMIs.
func (g *tableGen) fieldDefaultExpr(f *ir.Field) string {
	switch f.Type.Kind {
	case ir.TBool:
		if f.HasDefault && f.DefBool {
			return "true"
		}
		return "false"
	case ir.TFloat32:
		if f.HasDefault {
			return formatFloat(f.DefFloat, true)
		}
		return "0.0f"
	case ir.TFloat64:
		if f.HasDefault {
			return formatFloat(f.DefFloat, false)
		}
		return "0.0"
	case ir.TInt, ir.TBits, ir.TFixed:
		// a fixed default is held RAW in the IR (units × 2^F, SPEC.md §4.6),
		// which is what the storage holds, so it renders like any integer
		if f.HasDefault && f.DefInt != nil {
			signed := ir.TableKindSigned(ir.TableScalarKind(f))
			width := 4
			if f.Type.Width > 32 {
				width = 8
			}
			if f.Type.Width == 128 {
				width = 16
			}
			return tableIntLit(f.DefInt, signed, width)
		}
		return "0"
	case ir.TNamed:
		switch f.Type.Ref.(type) {
		case *ir.Enum:
			if f.HasDefault && f.DefVariant != "" {
				return f.Type.Name + "::" + f.DefVariant
			}
			return f.Type.Name + "::None"
		case *ir.Flags:
			return flagsDefaultExpr(f)
		}
	}
	return "0"
}

// ---- storage (table declarations only; closure types come from <Base>.h) ----

func (g *tableGen) emitTableStruct(st *ir.Struct) {
	g.pf("%s", ir.DocComment(st.Doc, "", "//"))
	g.pf("// table %s — TABLE-wire storage: relocatable, bounded, defaults in the\n", st.Name)
	g.pf("// member initializers (docs/SPEC-TABLES.md)\n")
	g.pf("struct %s\n{\n", st.Name)
	prevGuard := ""
	for _, f := range st.Fields {
		if f.Guard != prevGuard {
			if f.Guard != "" {
				g.pf("\n    // %s — guarded fields stay off the wire when the guard says so;\n", f.Guard)
				g.pf("    // a read's prefilled defaults stand in for the untaken side\n")
			} else {
				g.pf("\n")
			}
			prevGuard = f.Guard
		}
		g.pf("%s", ir.DocComment(f.Doc, "    ", "//"))
		g.emitTableStorageField(f)
	}
	g.pf("};\n\n")
}

func (g *tableGen) emitTableStorageField(f *ir.Field) {
	if f.IsMap() {
		// A MAP FIELD IS SIXTEEN BYTES (docs/SPEC-TABLES.md §2.8, §7.2): a
		// self-relative reference to the entry array and the live count, then
		// padding to eight — one member of a TableMap, so a port that walked
		// two pieces would account for twelve bytes where sixteen are written.
		// The ENTRIES are not here: they are by-value records inside the
		// holder's node extent, laid after the record's own storage.
		g.pf("    TableMap<%s> %s; // %s — the sorted entry array, empty until an insert\n", f.MapEntry.Name, f.Name, ir.TableTypeSpelling(f))
		if f.Type.Optional {
			// `?map[K]V` — the map beside its presence bool (docs/SPEC-TABLES.md
			// §2.8, §2.3): ABSENT, PRESENT-EMPTY and PRESENT-WITH-ENTRIES are
			// three values, and presence decides whether the field rides. The
			// oracle is internal/codegen/gotable/mappresence_test.go TestGoMapPresence.
			g.pf("    bool %s_present = false; // ?%s: absent until set\n", f.Name, tableFieldTypeName(f))
		}
		return
	}
	if f.IsList() {
		// AN UNBOUNDED ARRAY FIELD IS SIXTEEN BYTES (docs/SPEC-TABLES.md §2.9,
		// §7.2): the map's slot exactly, a self-relative reference to the
		// element array and the live count, then padding to eight. The ELEMENTS
		// are not here: they are by-value records inside the holder's node
		// extent, laid after the record's own storage.
		g.pf("    %s %s; // %s: the element array, empty until an Add\n", g.listStorageType(f), f.Name, ir.TableTypeSpelling(f))
		return
	}
	if f.Type.Pointer {
		// a pointer is EIGHT BYTES and no address: an arena offset while the
		// builder is mutable, a self-relative delta once packed. That is what
		// keeps a pointer-bearing table relocatable in both forms. An ARRAY
		// of pointers is that slot per element (docs/SPEC-TABLES.md §2.1). A BYTE
		// BUFFER is the same slot naming a blob node (docs/SPEC-TABLES.md §2.5).
		if f.Type.Blob() {
			g.pf("    TableRef %s; // *%s — a byte buffer at its used size, null until assigned\n", f.Name, blobWord(f))
			return
		}
		g.noteRef(f.Type.Name)
		switch f.Array {
		case ir.ArrayFixed:
			g.pf("    TableRef %s[%d]; // [%d]*%s — every slot null until assigned\n", f.Name, f.ArrayBound, f.ArrayBound, f.Type.Name)
		case ir.ArrayCounted:
			g.pf("    TableRef %s[%d]; // [..%d]*%s — used count beside it; every slot null until assigned\n", f.Name, f.ArrayBound, f.ArrayBound, f.Type.Name)
			g.pf("    int32_t %s_count = %s\n", f.Name, bornCount(f))
		default:
			g.pf("    TableRef %s; // *%s — null until assigned\n", f.Name, f.Type.Name)
		}
		return
	}
	typ, selfInit := g.cppFieldType(f.Type)
	align16 := ""
	if f.Type.Width == 128 && (f.Type.Kind == ir.TInt || f.Type.Kind == ir.TFixed) {
		// SIXTEEN BYTES AT SIXTEEN on every compiler (docs/SPEC-TABLES.md §7.2,
		// §19.3): native __int128 is already 16-aligned and the emulated pair
		// is not, and the layout the cook and the block are laid out by is
		// the compiler's one model, asserted below. Keep alignas on the member
		// declaration rather than inside TableKeyed<T, E>'s template argument
		// (-Werror=ignored-attributes on GCC).
		align16 = "alignas( 16 ) "
	}
	switch {
	case f.Type.TextUnbounded():
		g.pf("    TableRef %s; // string — an unbounded text slot in the node extent (§2.13.1)\n", f.Name)
	case f.Type.Kind == ir.TString && hasByteDefault(f):
		g.pf("    char %s[%d + 1] = %s; // string(%d): max length, used length beside it; the declared default\n", f.Name, f.Type.Size, cStringLit(f.DefBytes), f.Type.Size)
		g.pf("    int32_t %s_length = %d;\n", f.Name, len(f.DefBytes))
	case f.Type.Kind == ir.TString:
		g.pf("    char %s[%d + 1] = {}; // string(%d): max length, used length beside it\n", f.Name, f.Type.Size, f.Type.Size)
		g.pf("    int32_t %s_length = 0;\n", f.Name)
	case f.Type.Kind == ir.TBytes && hasByteDefault(f):
		g.pf("    uint8_t %s[%d] = %s; // bytes(%d): fixed buffer, used length beside it; the declared default\n", f.Name, f.Type.Size, byteListLit(f.DefBytes), f.Type.Size)
		g.pf("    int32_t %s_length = %d;\n", f.Name, len(f.DefBytes))
	case f.Type.Kind == ir.TBytes:
		g.pf("    uint8_t %s[%d] = {}; // bytes(%d): fixed buffer, used length beside it\n", f.Name, f.Type.Size, f.Type.Size)
		g.pf("    int32_t %s_length = 0;\n", f.Name)
	case f.KeyEnum != "":
		// ONE SLOT PER NAMED VARIANT, the key k at index k-1: nothing is
		// stored for None, and the accessor is the only place the shift
		// appears. Every named slot exists, so there is no count companion,
		// and the type derives its own extent from the enum — nothing outside
		// the array names its size (docs/SPEC-TABLES.md §2.4).
		//
		// THE ` = {}` IS THE HOLDER'S, NOT THE TEMPLATE'S (schema#335): the
		// element's own initializers carry a self-initialising type's declared
		// defaults, so it gets none — the same rule the fixed and counted
		// arrays follow, and the half of #320 that keeps cl off O(bytes) in its
		// front end. A scalar element has no initializer of its own, so the
		// member states the zero; `<Name>Reset` fills either with one loop
		// (docs/SPEC-TABLES.md §8.1).
		g.noteRef(f.KeyEnum)
		g.pf("    %sTableKeyed<%s, %s> %s%s; // [%s]: one slot per named variant, keyed by the value\n",
			align16, typ, f.KeyEnum, f.Name, tableArrayInit(selfInit), f.KeyEnum)
	case f.Array == ir.ArrayFixed:
		g.pf("    %s%s %s[%d]%s;\n", align16, typ, f.Name, f.ArrayBound, tableArrayInit(selfInit))
	case f.Array == ir.ArrayCounted:
		g.pf("    %s%s %s[%d]%s; // used count beside it; count in [%d, %d]\n", align16, typ, f.Name, f.ArrayBound, tableArrayInit(selfInit), f.BornCount(), f.ArrayBound)
		g.pf("    int32_t %s_count = %s\n", f.Name, bornCount(f))
	default:
		init := ""
		if !selfInit {
			init = " = " + g.fieldDefaultExpr(f)
		}
		g.pf("    %s%s %s%s;\n", align16, typ, f.Name, init)
	}
	if f.Type.Optional {
		// `?T` — the value plus its presence bool, and nothing else: the
		// holder stays a fixed-size struct (docs/SPEC-TABLES.md §2.3). PRESENCE,
		// not content, decides whether the field rides.
		g.pf("    bool %s_present = false; // ?%s: absent until set\n", f.Name, tableFieldTypeName(f))
	}
}

// tableArrayInit renders an array member's initializer. An element type that
// initializes itself — a generated struct, a union, a native mapping — needs
// none: default-initializing the array runs the element type's own member
// initializers, and value-initializing it does the same, so ` = {}` states
// what already holds. It is also the expensive half of #320 (below), which is
// why the redundant form is not kept for symmetry. A scalar element type has
// no initializers of its own and keeps the braces.
func tableArrayInit(selfInit bool) string {
	if selfInit {
		return ""
	}
	return " = {}"
}

// ---- prefill: the declared defaults, one member at a time ----
//
// Every site that needs a closure member's declared defaults calls its
// `<T>Reset` — the read path before it overlays, and the descriptor's reset
// column. None of them writes `T{}` over the whole object.
//
// THE REASON IS A COMPILE-TIME ONE, MEASURED (#320). cl 19.51 expands a
// value-initialisation of a large aggregate element by element in its front
// end, at O(bytes) rather than O(declarations). Against blockdemo::RenderFrame
// — 7,879,320 bytes over ~105,000 rows — each `T{}` cost ~6 s and ` = {}` on
// the array members another ~5 s, so a translation unit with that table in
// scope cost cl ~20 s against clang's 0.15 s, all of it in the front end
// (c1xx 19.85 s, c2 0.03 s, zero functions generated). Resetting each element in place in one loop is
// the same work at run time and the cost of a single element at compile time.
func (g *tableGen) emitTableResetDeclarations(members []*ir.Struct) {
	g.pf("// ---- prefill: the declared defaults, in place (docs/SPEC-TABLES.md) ----\n\n")
	for _, st := range members {
		g.pf("inline void %sReset( %s & value );\n", st.Name, st.Name)
	}
	g.pf("\n")
}

func (g *tableGen) emitTableReset(st *ir.Struct) {
	owner := g.owner
	g.owner = st
	defer func() { g.owner = owner }()
	// A closure `type` shares packet storage, but table defaults are this
	// wire's: an absent counted array is empty even when its packet constructor
	// starts at a positive minimum. Reset members through the table rules so
	// that distinction also reaches nested values and every backing array slot.
	g.pf("inline void %sReset( %s & value )\n{\n", st.Name, st.Name)
	if len(st.Fields) == 0 {
		g.pf("    (void) value;\n")
	}
	for _, f := range st.Fields {
		g.emitTableResetField(f)
	}
	g.pf("}\n\n")
}

func (g *tableGen) emitTableResetField(f *ir.Field) {
	g.emitTableResetAt("value."+f.Name, f)
}

// emitTableResetAt is [emitTableResetField] at an arbitrary member expression:
// a table field (`value.n`) or a union arm (`value.body.spans`). gcc refuses
// `array = {}` assignment and a pointer arm is a TableRef, not the pointee.
func (g *tableGen) emitTableResetAt(expr string, f *ir.Field) {
	if f.IsMap() {
		// a fresh map is EMPTY (docs/SPEC-TABLES.md §2.8): the reference is
		// null in both encodings and the live count is zero. The builder's
		// head and its segments are the arena's, and Reset does not free them
		// — the arena's own reset is what reclaims a dead entry's storage.
		g.pf("    %s.entries.value = 0; // %s: empty\n", expr, ir.TableTypeSpelling(f))
		g.pf("    %s.count = 0;\n", expr)
		g.pf("    %s.padding = 0;\n", expr)
		if f.Type.Optional {
			g.pf("    %s_present = false;\n", expr)
		}
		return
	}
	if f.IsList() {
		// a fresh list is EMPTY (docs/SPEC-TABLES.md §2.9), on the map's terms:
		// the reference is null in both encodings and the live count is zero
		g.pf("    %s.elements.value = 0; // %s: empty\n", expr, ir.TableTypeSpelling(f))
		g.pf("    %s.count = 0;\n", expr)
		g.pf("    %s.padding = 0;\n", expr)
		return
	}
	if f.Type.Pointer {
		switch f.Array {
		case ir.ArrayNone:
			g.pf("    %s.value = 0; // *%s — null\n", expr, pointeeName(f))
		default:
			index := resetIndex(expr)
			g.pf("    for ( int32_t %s = 0; %s < %d; %s++ ) { %s[%s].value = 0; } // [%d]*%s — every slot null\n", index, index, f.ArrayBound, index, expr, index, f.ArrayBound, f.Type.Name)
			if f.Array == ir.ArrayCounted {
				g.pf("    %s_count = %s\n", expr, bornCount(f))
			}
		}
		return
	}
	typ, selfInit := g.cppFieldType(f.Type)
	switch {
	case f.Type.TextUnbounded():
		g.pf("    %s.value = 0;\n", expr)
	case f.Type.Kind == ir.TString && hasByteDefault(f):
		g.pf("    memset( %s, 0, sizeof( %s ) );\n", expr, expr)
		g.pf("    memcpy( %s, %s, %d ); // the declared default\n", expr, cStringLit(f.DefBytes), len(f.DefBytes))
		g.pf("    %s_length = %d;\n", expr, len(f.DefBytes))
	case f.Type.Kind == ir.TBytes && hasByteDefault(f):
		g.emitBytesDefaultLocal(f)
		g.pf("    memset( %s, 0, sizeof( %s ) );\n", expr, expr)
		g.pf("    memcpy( %s, %s_default, %d ); // the declared default\n", expr, f.Name, len(f.DefBytes))
		g.pf("    %s_length = %d;\n", expr, len(f.DefBytes))
	case f.Type.Kind == ir.TString, f.Type.Kind == ir.TBytes:
		g.pf("    memset( %s, 0, sizeof( %s ) );\n", expr, expr)
		g.pf("    %s_length = 0;\n", expr)
	case f.KeyEnum != "":
		slots := expr
		if g.owner != nil && g.owner.IsTable {
			slots = expr + ".slots"
		}
		g.emitTableResetArray(slots, f.ArrayBound, typ, selfInit, f)
	case f.Array == ir.ArrayFixed:
		g.emitTableResetArray(expr, f.ArrayBound, typ, selfInit, f)
	case f.Array == ir.ArrayCounted:
		g.emitTableResetArray(expr, f.ArrayBound, typ, selfInit, f)
		g.pf("    %s_count = %s\n", expr, bornCount(f))
	case selfInit:
		g.emitTableResetOne(expr, typ, f)
	default:
		g.pf("    %s = %s;\n", expr, g.fieldDefaultExpr(f))
	}
	if f.Type.Optional {
		g.pf("    %s_present = false;\n", expr)
	}
}

// emitTableResetArray gives every element the declared defaults in place, in
// one loop whose body is one element's reset. Compiling this costs one element
// whatever the bound is.
//
// Each element is reset in place rather than copied from element 0: the copy
// form (`x[i] = x[0]`), once inlined into an enclosing Reset of a keyed or
// array slot, made gcc's -Wstringop-overflow misread the copy's destination
// and report a write past the end of the struct's first member, in every
// translation unit that includes the header. Resetting in place writes the
// same defaults and needs no aliasing proof.
//
// The loop's index is named by [resetIndex] from the element expression, so a
// loop emitted inside another (an array of unions whose arm is itself an
// array) never shadows the enclosing index.
func (g *tableGen) emitTableResetArray(expr string, bound int64, typ string, selfInit bool, f *ir.Field) {
	if bound <= 0 {
		return
	}
	if !selfInit {
		// a scalar element's array carries ` = {}`, which gives every element a
		// zero whatever the field's own default says (docs/SPEC-TABLES.md): a memset
		// is that, exactly
		g.pf("    memset( %s, 0, sizeof( %s ) );\n", expr, expr)
		return
	}
	if bound == 1 {
		g.emitTableResetOne(expr+"[0]", typ, f)
		return
	}
	index := resetIndex(expr)
	g.pf("    for ( int32_t %s = 0; %s < %d; %s++ )\n", index, index, bound, index)
	g.pf("    {\n")
	saved := g.indent
	g.indent = saved + "    "
	g.emitTableResetOne(expr+"["+index+"]", typ, f)
	g.indent = saved
	g.pf("    }\n")
}

// resetIndex names the index of a reset loop over expr: the first of i, j, k,
// then i3, i4 and on, that expr does not already subscript with. A loop emitted
// inside another loop's body indexes an expression that carries every
// enclosing index, so the name it picks is one no enclosing loop declares.
func resetIndex(expr string) string {
	for depth := 0; ; depth++ {
		name := fmt.Sprintf("i%d", depth)
		if depth < 3 {
			name = string(rune('i' + depth))
		}
		if !strings.Contains(expr, "["+name+"]") {
			return name
		}
	}
}

// emitTableResetOne gives one self-initializing member its declared defaults:
// through the element type's own Reset where this header emits one — so a
// table nested inside a table stays O(declarations) too — and otherwise, for a
// union or a native mapping, through the value-init its own declaration means.
func (g *tableGen) emitTableResetOne(expr, typ string, f *ir.Field) {
	if name, ok := g.tableResetName(f.Type, typ); ok {
		g.pf("    %sReset( %s );\n", name, expr)
		return
	}
	if un, ok := f.Type.Ref.(*ir.Union); ok && f.Type.Kind == ir.TNamed {
		// Prefill of a field appended UNDER AN ARM reads the arm's fresh image
		// (bill §12.6). The union constructor only sets the tag to None, so
		// each arm is Reset to its declared defaults, then the tag is None.
		last := -1
		for i, v := range un.Variants {
			g.emitTableResetArm(expr, v)
			if v.F != nil {
				last = i
			}
		}
		// A counted [A..B] arm is born at count A (SPEC §4.6), and the arms
		// share their storage: an arm reset after it may have zeroed the
		// count, so each such arm's birth count is stated again last.
		for i, v := range un.Variants {
			if i != last && v.F != nil && v.F.Array == ir.ArrayCounted && armCompanioned(v) && v.F.BornCount() > 0 {
				g.pf("    %s = %d; // the arm's birth count, after the overlapping arms' resets (§4.6)\n", armCount(expr, v), v.F.BornCount())
			}
		}
		g.pf("    %s.type = %sType::None;\n", expr, un.Name)
		return
	}
	g.pf("    %s = %s();\n", expr, g.typeRef(f.Type, typ))
}

// declRef spells a declared name (an enum, a type, a table, a union) where a
// name the generated code declares for itself may be in scope: a parameter
// (ids, value, r, path), a local (count, tail, kind, body_len), a loop
// variable or a lambda's parameter (v). Every such name starts lowercase, so
// a declared name that starts lowercase is spelled from the global root,
// `::<package>::name`, which no local can hide; the rest are spelled bare, as
// before (SPEC §4.6, Generator-name safety). The test is on the DECLARED
// spelling: a name the type escape respelled is decided as the schema wrote
// it, so the escape stays faithful (TestCppTypeEscapeIsFaithful), and the
// pass after the emitter writes a marked one back as `::<package>::<C++ spelling>`.
func (g *tableGen) declRef(name, declared string) string {
	if declared == "" || (declared[0] < 'a' || declared[0] > 'z') && declared[0] != '_' {
		return name
	}
	return "::" + g.unit.Package + "::" + name
}

// enumRefName is declRef for an enum named by its (possibly respelled) name.
func (g *tableGen) enumRefName(name string) string {
	declared := name
	if e := g.unit.Enums[name]; e != nil {
		declared = e.DeclaredName()
	}
	return g.declRef(name, declared)
}

// typeRef is declRef for a field type's C++ spelling: a declared type spelled
// as its name is qualified, and a scalar, a native mapping or anything else
// cppFieldType answers is left as it is.
func (g *tableGen) typeRef(t ir.FieldType, typ string) string {
	if t.Kind != ir.TNamed || typ != t.Name {
		return typ
	}
	return g.declRef(typ, t.DeclaredName())
}

// emitTableResetArm resets ONE union arm at its overlay storage (emitArmStorage):
// a pointer or blob is a TableRef, a counted array or a string rides in an
// unnamed struct with a companion, a fixed array is the array itself. gcc
// refuses `array = {}` assignment, and a pointer arm is not the pointee.
func (g *tableGen) emitTableResetArm(base string, v ir.UnionVariant) {
	if v.F == nil {
		return
	}
	f := v.F
	if f.Type.Pointer && f.Array == ir.ArrayNone {
		g.pf("    %s.value = 0; // *%s — null\n", base+"."+v.Name, pointeeName(f))
		return
	}
	expr := armValue(base, v)
	if armCompanioned(v) {
		if f.Array == ir.ArrayCounted {
			typ, selfInit := g.cppFieldType(f.Type)
			if f.Type.Pointer {
				index := resetIndex(expr)
				g.pf("    for ( int32_t %s = 0; %s < %d; %s++ ) { %s[%s].value = 0; } // [..%d]*%s — every slot null\n", index, index, f.ArrayBound, index, expr, index, f.ArrayBound, f.Type.Name)
			} else {
				g.emitTableResetArray(expr, f.ArrayBound, typ, selfInit, f)
			}
			g.pf("    %s = %d;\n", armCount(base, v), f.BornCount()) // born at the declared minimum (SPEC §4.6)
			return
		}
		g.pf("    memset( %s, 0, sizeof( %s ) );\n", expr, expr)
		g.pf("    %s = 0;\n", armCount(base, v))
		return
	}
	if f.Array == ir.ArrayFixed {
		typ, selfInit := g.cppFieldType(f.Type)
		if f.Type.Pointer {
			index := resetIndex(expr)
			g.pf("    for ( int32_t %s = 0; %s < %d; %s++ ) { %s[%s].value = 0; } // [%d]*%s — every slot null\n", index, index, f.ArrayBound, index, expr, index, f.ArrayBound, f.Type.Name)
		} else {
			g.emitTableResetArray(expr, f.ArrayBound, typ, selfInit, f)
		}
		return
	}
	g.emitTableResetAt(expr, f)
}

// tableResetName names the member type's Reset when the storage spelling IS
// the generated type. A native mapping stores a hand type whose Reset no
// header emits, and a union is not a struct; both take the value-init their
// own declaration means.
func (g *tableGen) tableResetName(t ir.FieldType, typ string) (string, bool) {
	if _, ok := t.Ref.(*ir.Struct); !ok || typ != t.Name {
		return "", false
	}
	return t.Name, true
}

// ---- enum identity on the table wire (docs/SPEC-TABLES.md §5) ----

// keyedSlots renders a keyed array's RAW slot storage, the form the codecs
// index by slot number rather than by variant.
//
// A TABLE's keyed field is a TableKeyed<>, whose slots sit behind `.slots`; a
// closure `type`'s field is its PACKET storage — a plain array — because a
// type's struct is a raw struct emitted by the packet backend, and nothing on
// this wire changes that (docs/SPEC-TABLES.md §2.4). Both are `E.Max` elements with
// the key k at index k-1, so only the spelling differs.
func (g *tableGen) keyedSlots(owner string, f *ir.Field) string {
	if g.owner != nil && g.owner.IsTable {
		return owner + f.Name + ".slots"
	}
	return owner + f.Name
}

// arrayBase renders the indexable storage of any array field: a keyed one's
// raw slots, and every other one's plain array. `access` is the owner
// expression WITH its member operator — "value.", "src.", "node->".
func (g *tableGen) arrayBase(access string, f *ir.Field) string {
	name := access + f.Name
	if f.KeyEnum != "" && g.owner != nil && g.owner.IsTable {
		return name + ".slots"
	}
	return name
}

// enumRef returns the enum a field's values come from, or nil.
func enumRef(f *ir.Field) *ir.Enum {
	if f.Type.Kind != ir.TNamed {
		return nil
	}
	e, _ := f.Type.Ref.(*ir.Enum)
	return e
}

// tableEnums collects, in first-use order, every enum whose values ride in the
// members this file emits codecs for.
func tableEnums(members []*ir.Struct) []*ir.Enum {
	seen := map[string]bool{}
	var out []*ir.Enum
	add := func(e *ir.Enum) {
		if e != nil && !seen[e.Name] {
			seen[e.Name] = true
			out = append(out, e)
		}
	}
	for _, st := range members {
		for _, f := range st.Fields {
			// an enum-keyed array's KEY rides as a variant hash too, so its
			// enum needs the identity pair even when no field has that type
			add(f.KeyEnumRef)
			if f.Type.Kind != ir.TNamed {
				continue
			}
			if e, isEnum := f.Type.Ref.(*ir.Enum); isEnum {
				add(e)
			}
			// AN ENUM ARM rides as a variant hash exactly as an enum field
			// does (docs/SPEC-TABLES.md §2.6), through a nested union arm
			// too, so its identity pair is owed here as well
			if un, isUnion := f.Type.Ref.(*ir.Union); isUnion {
				addArmEnums(un, add, map[*ir.Union]bool{})
			}
		}
	}
	return out
}

func addArmEnums(un *ir.Union, add func(*ir.Enum), seen map[*ir.Union]bool) {
	if seen[un] {
		return
	}
	seen[un] = true
	for _, v := range un.Variants {
		if v.F == nil || v.F.Type.Kind != ir.TNamed {
			continue
		}
		switch ref := v.F.Type.Ref.(type) {
		case *ir.Enum:
			add(ref)
		case *ir.Union:
			addArmEnums(ref, add, seen)
		}
	}
}

// emitEnumIdentity emits one enum's value <-> table-wire id pair. Behind a
// macro guard, not `#pragma once`: two files of a unit may both reach the same
// enum, and each emits the pair into its own header — one definition survives
// per translation unit whatever the include order.
func (g *tableGen) emitEnumIdentity(e *ir.Enum) {
	guard := strings.ToUpper(g.unit.Package) + "_SCHEMA_TABLE_ENUM_" + strings.ToUpper(e.Name)
	g.pf("// %s on the TABLE wire: a value rides under its OWN kind 30, carrying the\n", e.Name)
	g.pf("// REFERENCE to its variant name's id, whatever the declaration-side storage\n")
	g.pf("// width — so a variant may be added anywhere, removed, or reordered and old\n")
	g.pf("// data still reads (docs/SPEC-TABLES.md §3, §5). None is the ZERO REFERENCE,\n")
	g.pf("// the one value that names no id, so no declared variant can be mistaken for it.\n")
	g.pf("#ifndef %s\n#define %s\n", guard, guard)
	g.pf("inline bool TableEnumRef( TableIds & ids, %s value, uint64_t & ref )\n{\n", g.declRef(e.Name, e.DeclaredName()))
	g.pf("    switch ( value )\n    {\n")
	g.pf("        case %[1]s::None:\n            ref = 0;\n            return true;\n", e.Name)
	for i, v := range e.Variants {
		// The switch chooses the variant at runtime, but each arm names one
		// constant ID and can use that ID's known ordinal like a field header.
		g.pf("        case %[1]s::%[2]s:\n            ref = %[3]s;\n            return true;\n", e.Name, v, g.wireRef(ir.TableWireId(e.VariantWireName(i))))
	}
	g.pf("        default: return false; // no variant names this value: no wire identity\n")
	g.pf("    }\n}\n")
	if g.anyVariable {
		// the same answer over the RETAIN family's merged table
		// (docs/SPEC-TABLES.md §6.6): a key or a variant this build can name
		// takes its entry from the generated table exactly as it always did,
		// and the overload is what lets one codec serve both families.
		g.pf("inline bool TableEnumRef( TableRetainIds & ids, %s value, uint64_t & ref )\n{\n", g.declRef(e.Name, e.DeclaredName()))
		g.pf("    switch ( value )\n    {\n")
		g.pf("        case %[1]s::None:\n            ref = 0;\n            return true;\n", e.Name)
		for i, v := range e.Variants {
			g.pf("        case %[1]s::%[2]s:\n            ref = %[3]s;\n            return true;\n", e.Name, v, g.wireRef(ir.TableWireId(e.VariantWireName(i))))
		}
		g.pf("        default: return false;\n")
		g.pf("    }\n}\n")
	}
	g.pf("inline bool TableEnumNamed( %s value )\n{\n", g.declRef(e.Name, e.DeclaredName()))
	g.pf("    switch ( value )\n    {\n")
	g.pf("        case %s::None: return true;\n", e.Name)
	for _, v := range e.Variants {
		g.pf("        case %s::%s: return true;\n", e.Name, v)
	}
	g.pf("        default: return false;\n")
	g.pf("    }\n}\n")
	// THE MESSAGE FORM's half: the SLOT, a literal, with no id table in sight
	// (docs/SPEC-TABLES.md §3.3). A variant rides under its WIRE name; one the
	// message closure does not reach has no slot, so it answers false like a
	// value no variant names (every variant keeps its case: -Wswitch-enum).
	g.pf("inline bool TableEnumSlot( %s value, uint64_t & slot )\n{\n", g.declRef(e.Name, e.DeclaredName()))
	g.pf("    switch ( value )\n    {\n")
	g.pf("        case %[1]s::None:\n            slot = 0;\n            return true;\n", e.Name)
	for i, v := range e.Variants {
		slot, ok := g.slots[ir.TableVocabularyEntry{Id: ir.TableWireId(e.VariantWireName(i))}.Key()]
		if !ok {
			g.pf("        case %[1]s::%[2]s:\n            return false; // outside the message closure: no slot\n", e.Name, v)
			continue
		}
		g.pf("        case %[1]s::%[2]s:\n            slot = %[3]d;\n            return true;\n", e.Name, v, slot)
	}
	g.pf("        default: return false; // no variant names this value: no wire identity\n")
	g.pf("    }\n}\n")
	g.pf("inline bool TableEnumId( %s value, uint64_t & id )\n{\n", g.declRef(e.Name, e.DeclaredName()))
	g.pf("    switch ( value )\n    {\n")
	g.pf("        case %[1]s::None:\n            id = 0;\n            return true;\n", e.Name)
	for i, v := range e.Variants {
		g.pf("        case %[1]s::%[2]s:\n            id = 0x%016[3]xull;\n            return true;\n", e.Name, v, ir.TableWireId(e.VariantWireName(i)))
	}
	g.pf("        default: return false; // no variant names this value: no wire identity\n")
	g.pf("    }\n}\n")
	g.pf("inline bool TableEnumValue( uint64_t id, %s & out )\n{\n", g.declRef(e.Name, e.DeclaredName()))
	g.pf("    switch ( id )\n    {\n")
	for i, v := range e.Variants {
		g.pf("        case 0x%016[1]xull:\n            out = %[2]s::%[3]s;\n            return true;\n", ir.TableWireId(e.VariantWireName(i)), e.Name, v)
	}
	g.pf("        default: return false; // an id this build cannot name\n")
	g.pf("    }\n}\n")
	g.pf("#endif // %s\n\n", guard)
}

// ---- guards ----

// tableGuardExprs composes each guarded field's branch condition from the
// wire tree ("value.a && !value.b" for nesting) so the writer and measurer
// keep untaken-branch fields off the wire — TLV's native optionality carries
// the branch, and the reader's prefilled defaults stand in for the untaken
// side.
func tableGuardExprs(st *ir.Struct) map[string]string {
	return guardWalk(st, "value.")
}

// tableGuardStrings is the value-free twin for the reflection descriptors
// ("at_rest", "!at_rest", "active && has_target").
func tableGuardStrings(st *ir.Struct) map[string]string {
	return guardWalk(st, "")
}

func guardWalk(st *ir.Struct, prefix string) map[string]string {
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
				pos, neg := prefix+item.Cond, "!"+prefix+item.Cond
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

// ---- measure ----

// emitTableMeasure emits <X>Measure (<X>MeasureBody where pointers reach): the
// EXACT encoded size of a value,
// no writing — the parallel-generation lever. Every nested table on the wire
// is length-prefixed, so a caller can measure subtables in parallel,
// prefix-sum offsets, and scatter-write disjoint ranges from N workers.
// Mirrors TableWrite's elision decisions branch for branch: for any value,
// Save writes exactly this many bytes into a buffer of exactly this size. A
// count or length outside its storage is the caller's bug, caught by the debug
// assert (storageAssert); a value the write side refuses in every build (an
// out-of-range union tag) measures as -1, exactly as the write side refuses it.
// framed is a length-shaped payload's cost: its own canonical length, then the
// bytes.
func framed(length string) string {
	return "TableLebBytes( (uint64_t) ( " + length + " ) ) + ( " + length + " )"
}

// storageAssert is the WRITE-SIDE STORAGE CHECK, DEBUG-ONLY BY RULE
// (docs/SPEC.md §5.1): a count or length that would index past the storage it
// describes is the programmer's bug, and C++ is an assert leg, so NDEBUG
// removes the check exactly as it removes every other write check and a
// release build carries none. The read side checks the same bound in every
// build.
func (g *tableGen) storageAssert(ind, expr string, bound int64) {
	g.storageAsserts = true
	g.pf("%sschema_assert( %s >= 0 && %s <= %d ); // storage invariant, debug only (§5.1)\n", ind, expr, expr, bound)
}

func (g *tableGen) storageAssertMin(ind, expr string, min, bound int64) {
	if min <= 0 {
		g.storageAssert(ind, expr, bound)
		return
	}
	g.storageAsserts = true
	g.pf("%sschema_assert( %s >= %d && %s <= %d ); // the declared [%d..%d] holds, debug only (§5.1)\n", ind, expr, min, expr, bound, min, bound)
}

// emitCountedRides declares rides_<name>: whether a counted array rides. An
// empty one elides, and so does a [Min..N]T holding its BIRTH VALUE — exactly
// Min elements, each at its default (docs/SPEC-TABLES.md §22.2; the reference
// is internal/tablewire encodeArray's allBirth and messageElides). A table
// element is at its default when its body is its terminator alone, which
// `tableAtDefault` answers for one element expression; the probe leaves
// nothing behind.
func (g *tableGen) emitCountedRides(f *ir.Field, ind string, tableAtDefault func(expr, ind string)) {
	g.pf("%sbool rides_%s = value.%s_count > 0;\n", ind, f.Name, f.Name)
	if !f.ElidesAtBirth() {
		return
	}
	born := f.BornCount()
	elem := fmt.Sprintf("value.%s[birth_i]", f.Name)
	g.pf("%sif ( value.%s_count == %d ) // the birth value elides (§22.2)\n%s{\n", ind, f.Name, born, ind)
	g.pf("%s    rides_%s = false;\n", ind, f.Name)
	g.pf("%s    for ( int32_t birth_i = 0; birth_i < %d && !rides_%s; birth_i++ )\n%s    {\n", ind, born, f.Name, ind)
	switch tableScalarKind(f) {
	case tkTable:
		was := g.elemIndex
		g.elemIndex = "birth_i"
		tableAtDefault(elem, ind+"        ")
		g.elemIndex = was
		g.pf("%s        if ( !birth_default ) { rides_%s = true; }\n", ind, f.Name)
	case tkUnion:
		g.pf("%s        if ( %s.type != %sType::None ) { rides_%s = true; }\n", ind, elem, f.Type.Name, f.Name)
	default:
		g.pf("%s        if ( %s ) { rides_%s = true; }\n", ind, g.fieldDiffers(f, elem), f.Name)
	}
	g.pf("%s    }\n%s}\n", ind, ind)
}

func (g *tableGen) emitTableMeasure(st *ir.Struct) {
	if g.isVar(st.Name) {
		g.pf("template <typename Ctx>\ninline int64_t %s( const Ctx & ctx, const TableNumbering & numbering, %s & ids, const %s & value%s )\n{\n",
			g.verb(st.Name, "MeasureBody"), g.idsType(), st.Name, g.retainParams())
		g.pf("    (void) ctx;\n    (void) numbering;\n")
	} else {
		g.pf("inline int64_t %s( %s & ids, const %s & value%s )\n{\n",
			g.verb(st.Name, "MeasureBody"), g.idsType(), st.Name, g.retainParams())
	}
	if len(st.Fields) == 0 {
		g.pf("    (void) value;\n    (void) ids; // empty type: presence is the payload\n")
	} else if g.unitHasRequired() {
		g.pf("    (void) value;\n")
	}
	g.pf("    int64_t bytes = 1; // the ZERO REFERENCE that ends the body\n")
	guards := tableGuardExprs(st)
	for _, f := range st.Fields {
		if cond, guarded := guards[f.Name]; guarded {
			g.pf("    if ( %s )\n    {\n", cond)
			g.indent = "    "
			g.emitTableMeasureField(f)
			g.indent = ""
			g.pf("    }\n")
			continue
		}
		g.emitTableMeasureField(f)
	}
	if g.retain {
		// WHERE THEY GO BACK: at the END of their own body, in the order
		// retained (docs/SPEC-TABLES.md §6.6). A body carrying a retained
		// field therefore does not ELIDE either, and needs no rule of its own
		// to say so: the tail is bytes, and elision asks whether a body has any.
		g.pf("    bytes += TableRetainTailMeasure( retain, ids, path );\n")
	}
	g.pf("    return bytes;\n}\n\n")
	if g.retain || g.isVar(st.Name) || st.IsMapEntry() {
		return
	}
	// the buffer-level entry: the FORM BYTE, the ROOT BODY and the ID TABLE,
	// which is the whole of a saved table (docs/SPEC-TABLES.md §3)
	if a := g.writeAdmits(st); a != "" {
		// declared here, ahead of every writer that asserts it; defined in
		// the fixed form beside the read-side bounds it shares a walk with
		g.pf("inline bool %s( const %s & value );\n\n", a, st.Name)
	}
	g.pf("inline int64_t %sMeasure( const %s & value )\n{\n", st.Name, st.Name)
	g.pf("    TableIds ids;\n")
	g.pf("    const int64_t body = %sMeasureBody( ids, value );\n", st.Name)
	g.pf("    if ( body < 0 || ids.overflow ) { return -1; }\n")
	// THE INTEGRITY TRAILER is counted only by a root that declares it
	// (docs/SPEC-TABLES.md §2.14, §3.4 THE FRAMING), as the Go oracle's
	// internal/codegen/gotable/integrity.go emitIntegrityMember adds four.
	trailer := ""
	if st.Integrity != "" {
		trailer = " + 4"
	}
	g.pf("    return 1 + body + TableIdsBytes( ids )%s;\n}\n\n", trailer)
}

// emitArrayBodyMeasure accumulates one ARRAY BODY's length into `into`: the
// element kind byte, the count, and the elements at their own framing
// (docs/SPEC-TABLES.md §3). `n` is the count expression and `access` the
// element expression carrying one %s for the loop variable.
func (g *tableGen) emitArrayBodyMeasure(f *ir.Field, elemKind int, into, n, access, ind, onBad, sfx string) {
	i := "elem_i" + sfx
	// an element is a STEP, and its index is the second half of the pair
	// (docs/SPEC-TABLES.md §6.6)
	was := g.elemIndex
	g.elemIndex = i
	defer func() { g.elemIndex = was }()
	if f.IsTextList() && f.TextTotal > 0 {
		tIdx := "total_i" + sfx
		elemExpr := fmt.Sprintf(access, tIdx)
		g.pf("%s{\n%s    int64_t spent%s = 0;\n", ind, ind, sfx)
		g.pf("%s    for ( int32_t %s = 0; %s < %s; %s++ )\n%s    {\n", ind, tIdx, tIdx, n, tIdx, ind)
		if ir.TextListUnbounded(f) {
			if ir.TextListOptional(f) {
				g.pf("%[1]s        if ( ( %[2]s ).value_present )\n%[1]s        {\n%[1]s            int32_t tlen%[3]s = 0;\n%[1]s            if ( schema_table_text_at_( ctx, ( %[4]s ).value, tlen%[5]s ) == NULL ) { %[6]s } if ( tlen%[7]s > 0 ) { spent%[8]s += (int64_t) tlen%[9]s; }\n%[1]s        }\n", ind, elemExpr, sfx, elemExpr, sfx, onBad, sfx, sfx, sfx)
			} else {
				g.pf("%[1]s        int32_t tlen%[2]s = 0;\n%[1]s        if ( schema_table_text_at_( ctx, ( %[3]s ).value, tlen%[4]s ) == NULL ) { %[5]s } if ( tlen%[6]s > 0 ) { spent%[7]s += (int64_t) tlen%[8]s; }\n", ind, sfx, elemExpr, sfx, onBad, sfx, sfx, sfx)
			}
		} else {
			if ir.TextListOptional(f) {
				g.pf("%s        if ( ( %s ).value_present && ( %s ).value_length > 0 ) { spent%s += (int64_t) ( %s ).value_length; }\n", ind, elemExpr, elemExpr, sfx, elemExpr)
			} else {
				g.pf("%s        if ( ( %s ).value_length > 0 ) { spent%s += (int64_t) ( %s ).value_length; }\n", ind, elemExpr, sfx, elemExpr)
			}
		}
		g.pf("%s    }\n", ind)
		g.pf("%s    if ( spent%s > %d ) { %s } // | total = %d (§2.13)\n%s}\n", ind, sfx, f.TextTotal, onBad, f.TextTotal, ind)
	}
	g.pf("%s%s += 1 + TableLebBytes( (uint64_t) ( %s ) ); // the element kind byte and the count\n", ind, into, n)
	switch elemKind {
	case tkString:
		g.pf("%sfor ( int32_t %s = 0; %s < %s; %s++ )\n%s{\n", ind, i, i, n, i, ind)
		elemExpr := fmt.Sprintf(access, i)
		if ir.TextListUnbounded(f) {
			g.pf("%s    int32_t elem_len%s = 0;\n", ind, sfx)
			g.pf("%s    const char * elem_text%s = schema_table_text_at_( ctx, ( %s ).value, elem_len%s );\n", ind, sfx, elemExpr, sfx)
			g.emitIfBlock(ind+"    ", fmt.Sprintf("if ( elem_text%s == NULL )", sfx), onBad, "")
			g.pf("%s    %s += %s;\n", ind, into, framed("elem_len"+sfx))
		} else {
			m := ir.TextListValue(f).Type.Size
			g.storageAssert(ind+"    ", "( "+elemExpr+" ).value_length", m)
			g.emitIfBlock(ind+"    ", fmt.Sprintf("if ( !TableUtf8Valid( (const uint8_t *) ( %s ).value, (uint64_t) ( %s ).value_length ) )", elemExpr, elemExpr), onBad, "")
			g.pf("%s    %s += %s;\n", ind, into, framed(fmt.Sprintf("( %s ).value_length", elemExpr)))
		}
		g.pf("%s}\n", ind)
	case tkTable:
		g.pf("%sfor ( int32_t %s = 0; %s < %s; %s++ )\n%s{\n", ind, i, i, n, i, ind)
		g.pf("%s    const int64_t elem_bytes%s = %s;\n", ind, sfx, g.measureCall(f, f.Type.Name, fmt.Sprintf(access, i)))
		g.emitIfBlock(ind+"    ", fmt.Sprintf("if ( elem_bytes%s < 0 )", sfx), onBad, "")
		if g.elemCache != "" {
			// KEPT FOR THE WRITE LOOP BELOW: the element's own length prefix
			// is this number, and re-deriving it walks the element again
			g.pf("%[1]s    if ( %[2]s < %[3]d ) { %[4]s[%[5]s] = elem_bytes%[6]s; }\n", ind, i, g.elemCacheSlots, g.elemCache, i, sfx)
		}
		g.pf("%s    %s += %s;\n%s}\n", ind, into, framed("elem_bytes"+sfx), ind)
	case tkEnum:
		g.pf("%sfor ( int32_t %s = 0; %s < %s; %s++ )\n%s{\n", ind, i, i, n, i, ind)
		g.pf("%s    uint64_t elem_ref%s = 0;\n", ind, sfx)
		g.emitDeprecatedVariantAssert(f, fmt.Sprintf(access, i), ind+"    ")
		g.emitIfBlock(ind+"    ", fmt.Sprintf("if ( !TableEnumRef( ids, %s, elem_ref%s ) )", fmt.Sprintf(access, i), sfx), onBad, " // no variant names this value")
		g.pf("%s    %s += TableLebBytes( elem_ref%s );\n%s}\n", ind, into, sfx, ind)
	case tkNodeIndex:
		g.pf("%sfor ( int32_t %s = 0; %s < %s; %s++ )\n%s{\n", ind, i, i, n, i, ind)
		g.emitSlotIndexMeasure(f, fmt.Sprintf(access, i), into, ind+"    ", onBad, sfx)
		g.pf("%s}\n", ind)
	case tkUnion:
		g.pf("%sfor ( int32_t %s = 0; %s < %s; %s++ )\n%s{\n", ind, i, i, n, i, ind)
		g.emitUnionElementMeasure(f, fmt.Sprintf(access, i), into, ind+"    ", onBad, sfx+"u")
		g.pf("%s}\n", ind)
	default:
		g.emitEnumElementCheckAt(f, access, n, ind, onBad, sfx)
		g.emitFloatElementCheckAt(elemKind, access, n, ind, onBad, sfx)
		g.pf("%s%s += (int64_t) ( %s ) * %d;\n", ind, into, n, tableKindWidth(elemKind))
	}
}

// emitFloatCheck is the MEASURE's half of the writer's finite rule
// (docs/SPEC-TABLES.md §3.3): a NaN or an infinity has no place on any wire,
// so the measure refuses it exactly where the save does. Nothing for a kind
// that is not a float.
func (g *tableGen) emitFloatCheck(kind int, expr, ind, onBad string) {
	if kind != tkF32 && kind != tkF64 {
		return
	}
	g.emitIfBlock(ind, fmt.Sprintf("if ( !TableFloatFinite( %s ) )", expr), onBad, " // a NaN or an infinity is refused (§3.3)")
}

// emitRequiredRangeCheck is the writer's range check. A `| required` field's
// is a refusal in every build. Any other field's is a debug assert, this
// assert leg's mechanism (docs/SPEC.md §5.1): ROW 1, a ranged integer or a
// fixed/ufixed raw value off its min/max; ROW 2, a bits(N) value wider than N;
// ROW 10, a compressed float off its float32 ends (docs/SPEC-TABLES.md §3.3).
func (g *tableGen) emitRequiredRangeCheck(f *ir.Field, expr, ind, onBad string) {
	g.emitFlagsWidthAssert(f, expr, ind)
	if !f.Required {
		g.emitWriteContractAssert(f, expr, ind)
		return
	}
	if f.HasFloatRange {
		if !f.Required {
			return
		}
		isF32 := f.Type.Kind == ir.TFloat32
		g.pf("%sif ( %s < %s || %s > %s ) { %s } // | required: out-of-range value refused (§2.3)\n",
			ind, expr, formatFloat(f.FMin, isF32), expr, formatFloat(f.FMax, isF32), onBad)
		return
	}
	kind := tableScalarKind(f)
	width := tableKindWidth(kind)
	signed := ir.TableKindSigned(kind) || (f.Type.Kind == ir.TInt && f.Type.Timestamp)
	if rlo, rhi, ok := ir.TableRawRange(f); ok {
		low, high := tableClampEnds(f, width)
		var conds []string
		if low {
			conds = append(conds, fmt.Sprintf("%s < %s", expr, tableIntLit(rlo, signed, width)))
		}
		if high {
			conds = append(conds, fmt.Sprintf("%s > %s", expr, tableIntLit(rhi, signed, width)))
		}
		if len(conds) > 0 && f.Required {
			g.pf("%sif ( %s ) { %s } // | required: out-of-range value refused (§2.3)\n",
				ind, strings.Join(conds, " || "), onBad)
		} else if len(conds) > 0 {
			g.storageAsserts = true
			g.pf("%sschema_assert( !( %s ) ); // off its min/max, debug only (SPEC.md §5.1 row 1)\n",
				ind, strings.Join(conds, " || "))
		}
	}
	if f.Type.Kind == ir.TBits && f.Type.Width < width*8 {
		maxv := (uint64(1) << f.Type.Width) - 1
		if f.Required {
			g.pf("%sif ( %s > %dull ) { %s } // | required: bits(%d) width check (§2.3)\n",
				ind, expr, maxv, onBad, f.Type.Width)
		} else {
			g.storageAsserts = true
			g.pf("%sschema_assert( %s <= %dull ); // bits(%d) wider than %d bits, debug only (SPEC.md §5.1 row 2)\n",
				ind, expr, maxv, f.Type.Width, f.Type.Width)
		}
	}
}

// flagsWidth is the reader W of a flags field narrower than 64 bits, and
// false for every other field: a mask bit at or above W is one this
// declaration names no variant for (docs/SPEC-TABLES.md §4, A TABLE LOAD
// HOLDS A MASK TO ITS WIDTH; docs/SPEC.md §4.2).
func flagsWidth(f *ir.Field) (int, bool) {
	if f.Type.Kind != ir.TNamed {
		return 0, false
	}
	fl, ok := f.Type.Ref.(*ir.Flags)
	if !ok || fl.WireBits >= 64 {
		return 0, false
	}
	return fl.WireBits, true
}

// emitFlagsWidthClamp holds a decoded mask to the W this reader declares: a
// bit at or above it refuses the WHOLE load out_of_range, and only the bits
// below W land. The newer reader reads old data, never the other way: an old
// reader that meets a newer writer mask refuses it by name and keeps nothing
// of it to write back (docs/SPEC-TABLES.md §4, A TABLE LOAD HOLDS A MASK TO
// ITS WIDTH). report is the spelling of the report pointer at the call site.
func (g *tableGen) emitFlagsWidthClamp(f *ir.Field, decoded, report, ind string) {
	w, ok := flagsWidth(f)
	if !ok {
		return
	}
	mask := fmt.Sprintf("0x%xull", (uint64(1)<<uint(w))-1)
	g.pf("%[1]sif ( ( (uint64_t) %[2]s >> %[3]d ) != 0 ) // a mask bit at or above W refuses the load (docs/SPEC-TABLES.md §4)\n%[1]s{\n%[1]s    %[2]s &= %[4]s;\n%[1]s    %[5]srefused = true;\n%[1]s    %[5]srefuse_reason = out_of_range;\n%[1]s}\n", ind, decoded, w, mask, report)
}

// emitFlagsWidthAssert is the writer half of the same rule: a mask with a bit
// at or above W is one its own reader refuses, so a same-build round trip must
// never write it. C++ is an assert leg, so this is a debug-only schema_assert
// (docs/SPEC.md §5.1), gone under NDEBUG.
func (g *tableGen) emitFlagsWidthAssert(f *ir.Field, expr, ind string) {
	if w, ok := flagsWidth(f); ok {
		g.pf("%sschema_assert( ( uint64_t( %s ) >> %d ) == 0 ); // the write contract, debug only: a mask bit at or above W (docs/SPEC-TABLES.md §4)\n", ind, expr, w)
	}
}

// emitWriteContractAssert is THE WRITE CONTRACT on a field that is not
// `required` (docs/SPEC.md §5.1 rows 1 and 2): a ranged integer outside its
// declared range and a bits(N) value past its width are the caller's bug,
// held by a DEBUG-ONLY assert exactly as the fixed-form and packet writers
// hold them, and gone under NDEBUG. Every build's refusal stays the `required`
// field's (emitRequiredRangeCheck). A FLOAT'S RANGE IS ROW 10 and is held the
// same way on every writer (no writer quantizes or clamps an off-range float
// in the build where its check is active), a float32's ends compared at
// float32. The test is spelled so a NaN passes it and reaches the finite
// rule's refusal (§3.3), which every build makes.
func (g *tableGen) emitWriteContractAssert(f *ir.Field, expr, ind string) {
	if f.HasFloatRange {
		g.emitFloatRangeAssert(f, expr, ind)
		return
	}
	kind := tableScalarKind(f)
	width := tableKindWidth(kind)
	signed := ir.TableKindSigned(kind) || (f.Type.Kind == ir.TInt && f.Type.Timestamp)
	if rlo, rhi, ok := ir.TableRawRange(f); ok {
		low, high := tableClampEnds(f, width)
		if low {
			g.storageAsserts = true
			g.pf("%sschema_assert( %s >= %s ); // the write contract, debug only (docs/SPEC.md §5.1 row 1)\n", ind, expr, tableIntLit(rlo, signed, width))
		}
		if high {
			g.storageAsserts = true
			g.pf("%sschema_assert( %s <= %s ); // the write contract, debug only (docs/SPEC.md §5.1 row 1)\n", ind, expr, tableIntLit(rhi, signed, width))
		}
	}
	if f.Type.Kind == ir.TBits && f.Type.Width < width*8 {
		g.storageAsserts = true
		g.pf("%sschema_assert( %s <= %dull ); // the write contract, debug only (docs/SPEC.md §5.1 row 2, bits(%d))\n", ind, expr, (uint64(1)<<f.Type.Width)-1, f.Type.Width)
	}
}

// emitFloatRangeAssert is row 10 of the write contract (docs/SPEC.md §5.1) on
// one ranged float: a debug-only schema_assert, C++ being an assert leg.
func (g *tableGen) emitFloatRangeAssert(f *ir.Field, expr, ind string) {
	g.storageAsserts = true
	isF32 := f.Type.Kind == ir.TFloat32
	g.pf("%sschema_assert( !( %s < %s ) && !( %s > %s ) ); // the write contract, debug only (docs/SPEC.md §5.1 row 10)\n",
		ind, expr, formatFloat(f.FMin, isF32), expr, formatFloat(f.FMax, isF32))
}

// emitFloatElementCheckAt is that rule over a float ARRAY's elements, the twin
// of emitEnumElementCheckAt: `expr` may carry one %s, which takes the loop
// variable, and the locals carry `sfx`.
func (g *tableGen) emitFloatElementCheckAt(kind int, expr, count, ind, onBad, sfx string) {
	if kind != tkF32 && kind != tkF64 {
		return
	}
	i := "finite_i" + sfx
	if strings.Contains(expr, "%s") {
		expr = fmt.Sprintf(expr, i)
	}
	g.pf("%sfor ( int32_t %s = 0; %s < %s; %s++ ) // every element must be finite (§3.3)\n", ind, i, i, count, i)
	g.pf("%s{\n%s    if ( !TableFloatFinite( %s ) ) { %s }\n%s}\n", ind, ind, expr, onBad, ind)
}

// emitSlotIndexMeasure adds ONE node index's canonical length to `into`: an
// index is a LEB128 like every other number on this wire, so its width depends
// on the numbering and a measure has to resolve it exactly as a save does
// (docs/SPEC-TABLES.md §3.1).
func (g *tableGen) emitSlotIndexMeasure(f *ir.Field, expr, into, ind, onBad, sfx string) {
	t, pointee, index := f.Type.Name, "slot_pointee"+sfx, "slot_index"+sfx
	g.pf("%s{\n%s    const %s * %s = %sAt( ctx, %s );\n", ind, ind, t, pointee, t, expr)
	g.pf("%s    uint64_t %s = 0;\n", ind, index)
	g.emitIfBlock(ind+"    ", fmt.Sprintf("if ( %s != NULL && !TableNumberingIndex( numbering, (const void *) %s, %s ) )", pointee, pointee, index), onBad, "")
	g.pf("%s    %s += TableLebBytes( %s );\n%s}\n", ind, into, index, ind)
}

func (g *tableGen) emitTableMeasureField(f *ir.Field) {
	if f.IsMap() {
		if f.Type.Optional {
			// `?map[K]V`: ABSENT measures nothing, PRESENT-EMPTY measures the
			// field header and the two-byte array body (docs/SPEC-TABLES.md §2.8;
			// internal/codegen/gotable/mappresence_test.go TestGoMapPresence)
			g.pf("    if ( value.%s_present ) // ?%s: presence decides, not content\n    {\n", f.Name, tableFieldTypeName(f))
			savedIndent := g.indent
			g.indent = savedIndent + "    "
			g.emitMapMeasureField(f)
			g.indent = savedIndent
			g.pf("    }\n")
			return
		}
		g.emitMapMeasureField(f)
		return
	}
	if f.IsList() {
		g.emitListMeasureField(f)
		return
	}
	id := tableFieldWireId(f)
	kind := tableScalarKind(f)
	width := tableKindWidth(kind)
	elemKind := kind
	if f.Type.Pointer && f.Array != ir.ArrayNone {
		elemKind = tkNodeIndex
	}
	switch {
	case f.Type.Optional:
		// an optional's PRESENCE is the payload: it rides even when the value
		// is entirely default, exactly as a pointer's pointee does — otherwise
		// absent and present-at-default would be one value on the wire
		g.pf("    if ( value.%s_present ) // ?%s: presence decides, not content\n    {\n", f.Name, tableFieldTypeName(f))
		switch {
		case f.Array != ir.ArrayNone:
			// an OPTIONAL ARRAY rides whole when present (docs/SPEC-TABLES.md
			// §2.3): the live count, ZERO INCLUDED — the two-byte body — where
			// the plain counted array elides at zero
			count := strconv.FormatInt(f.ArrayBound, 10)
			if f.Array == ir.ArrayCounted {
				g.storageAssert("        ", "value."+f.Name+"_count", f.ArrayBound)
				g.countMinAssert("        ", f)
				count = fmt.Sprintf("value.%s_count", f.Name)
			}
			g.pf("        const uint64_t ref_%s = %s;\n", f.Name, g.wireRef(id))
			g.pf("        int64_t body_%s = 0;\n", f.Name)
			g.emitArrayBodyMeasure(f, elemKind, "body_"+f.Name, count, "value."+f.Name+"[%s]", "        ", "return -1;", "")
			g.pf("        bytes += TableLebBytes( ref_%s ) + 1 + %s; // %s\n", f.Name, framed("body_"+f.Name), f.Name)
		case kind == tkTable:
			g.pf("        const uint64_t ref_%s = %s;\n", f.Name, g.wireRef(id))
			g.pf("        const int64_t body_%s = %s;\n", f.Name, g.measureCall(f, f.Type.Name, "value."+f.Name))
			g.pf("        if ( body_%s < 0 ) { return -1; }\n", f.Name)
			g.pf("        bytes += TableLebBytes( ref_%s ) + 1 + %s; // %s\n", f.Name, framed("body_"+f.Name), f.Name)
		case f.Type.TextUnbounded():
			g.pf("        int32_t len_%s = 0;\n", f.Name)
			g.pf("        const char * text_%s = schema_table_text_at_( ctx, value.%s, len_%s );\n", f.Name, f.Name, f.Name)
			g.pf("        if ( text_%s == NULL ) { return -1; }\n", f.Name)
			g.pf("        bytes += %s + %s; // %s\n", g.hdrBytes(id), framed(fmt.Sprintf("len_%s", f.Name)), f.Name)
		case f.Type.Kind == ir.TString:
			g.storageAssert("        ", "value."+f.Name+"_length", f.Type.Size)
			g.pf("        if ( !TableUtf8Valid( (const uint8_t *) value.%s, (uint64_t) value.%s_length ) ) { return -1; } // well-formed, no zero byte (§2.13)\n", f.Name, f.Name)
			g.pf("        bytes += %s + %s; // %s\n", g.hdrBytes(id), framed(fmt.Sprintf("value.%s_length", f.Name)), f.Name)
		case kind == tkEnum:
			g.pf("        uint64_t variant_%s = 0;\n", f.Name)
			g.pf("        if ( !TableEnumNamed( value.%s ) ) { return -1; } // no variant names this value\n", f.Name)
			g.emitDeprecatedVariantAssert(f, "value."+f.Name, "        ")
			g.pf("        const uint64_t ref_%s = %s;\n", f.Name, g.wireRef(id))
			g.pf("        if ( !TableEnumRef( ids, value.%s, variant_%s ) ) { return -1; }\n", f.Name, f.Name)
			g.pf("        bytes += TableLebBytes( ref_%s ) + 1 + TableLebBytes( variant_%s ); // %s: the variant's reference\n", f.Name, f.Name, f.Name)
		default:
			g.emitFloatCheck(kind, "value."+f.Name, "        ", "return -1;")
			g.pf("        bytes += %s + %d; // %s\n", g.hdrBytes(id), width, f.Name)
		}
		g.pf("    }\n")
	case f.KeyEnum != "":
		// enum-keyed: the body carries (key reference, L, element) triples, so
		// a slot lands by NAME however the enum moved. A slot at its default
		// elides like any default, and an empty array elides whole.
		g.pf("    {\n")
		g.pf("        const int32_t mark_%s = ids.count;\n", f.Name)
		g.pf("        const uint64_t ref_%s = %s;\n", f.Name, g.wireRef(id))
		g.pf("        int64_t pairs_%s = 0, body_%s = 0;\n", f.Name, f.Name)
		g.pf("        for ( int32_t i = 0; i < %d; i++ ) // [%s]: every stored slot is a named variant's\n        {\n", f.ArrayBound, f.KeyEnum)
		g.emitKeyedSlotRides(f, kind, "            ", "return -1;")
		switch kind {
		case tkTable:
			g.pf("            pairs_%[1]s++;\n            body_%[2]s += TableLebBytes( key_ref ) + %[3]s;\n", f.Name, f.Name, framed("elem_bytes"))
		case tkEnum:
			g.pf("            pairs_%[1]s++;\n            body_%[2]s += TableLebBytes( key_ref ) + %[3]s;\n", f.Name, f.Name, framed("TableLebBytes( element_ref )"))
		default:
			g.pf("            pairs_%[1]s++;\n            body_%[2]s += TableLebBytes( key_ref ) + TableLebBytes( %[3]d ) + %[4]d;\n", f.Name, f.Name, width, width)
		}
		g.pf("        }\n")
		if f.Required {
			// `| required` always rides (docs/SPEC-TABLES.md §2.3).
			g.pf("        if ( true ) // | required: the field always rides\n        {\n")
		} else {
			g.pf("        if ( pairs_%s > 0 )\n        {\n", f.Name)
		}
		g.pf("            const int64_t whole_%s = 1 + TableLebBytes( (uint64_t) pairs_%s ) + body_%s;\n", f.Name, f.Name, f.Name)
		g.pf("            bytes += TableLebBytes( ref_%s ) + 1 + %s; // %s\n", f.Name, framed("whole_"+f.Name), f.Name)
		g.pf("        }\n")
		g.pf("        else\n        {\n            ids.truncate( mark_%s );\n        } // an ELIDED field costs nothing in the id table either\n", f.Name)
		g.pf("    }\n")
	case f.Type.Pointer && f.Array == ir.ArrayCounted:
		// an ARRAY OF POINTERS (docs/SPEC-TABLES.md §2.1, §3.1): kind 14 with element
		// kind 17, N, then N node indices. CONTENT decides, as for any by-value
		// array: an empty one elides, and a live slot rides as its index, null as 0.
		g.storageAssert("    ", "value."+f.Name+"_count", f.ArrayBound)
		g.countMinAssert("    ", f)
		if f.Required {
			g.pf("    if ( true ) // | required: the field always rides (§2.3)\n    {\n")
		} else {
			g.pf("    if ( %s )\n    {\n", g.countedRidesTest(f, "    ", "return -1;"))
		}
		g.pf("        const uint64_t ref_%s = %s;\n", f.Name, g.wireRef(id))
		g.pf("        int64_t body_%s = 0;\n", f.Name)
		g.emitArrayBodyMeasure(f, tkNodeIndex, "body_"+f.Name, fmt.Sprintf("value.%s_count", f.Name), "value."+f.Name+"[%s]", "        ", "return -1;", "")
		g.pf("        bytes += TableLebBytes( ref_%s ) + 1 + %s; // %s: [..%d]*%s\n", f.Name, framed("body_"+f.Name), f.Name, f.ArrayBound, f.Type.Name)
		g.pf("    }\n")
	case f.Type.Pointer && f.Array == ir.ArrayFixed:
		// a FIXED array of pointers holding only null is all-default and elides;
		// one non-null slot makes it ride whole, every slot as its index (§3.1)
		g.pf("    {\n")
		if f.Required {
			g.pf("        if ( true ) // | required: the field always rides (§2.3)\n        {\n")
		} else {
			g.pf("        bool any_%s = false;\n", f.Name)
			g.pf("        for ( int32_t i = 0; i < %d; i++ )\n        {\n            if ( %sAt( ctx, value.%s[i] ) != NULL )\n            {\n                any_%s = true;\n                break;\n            }\n        }\n", f.ArrayBound, f.Type.Name, f.Name, f.Name)
			g.pf("        if ( any_%s )\n        {\n", f.Name)
		}
		g.pf("            const uint64_t ref_%s = %s;\n", f.Name, g.wireRef(id))
		g.pf("            int64_t body_%s = 0;\n", f.Name)
		g.emitArrayBodyMeasure(f, tkNodeIndex, "body_"+f.Name, strconv.FormatInt(f.ArrayBound, 10), "value."+f.Name+"[%s]", "            ", "return -1;", "")
		g.pf("            bytes += TableLebBytes( ref_%s ) + 1 + %s; // %s: [%d]*%s\n", f.Name, framed("body_"+f.Name), f.Name, f.ArrayBound, f.Type.Name)
		g.pf("        }\n")
		g.pf("    }\n")
	case f.Type.Blob():
		g.pf("    {\n")
		g.pf("        const TableBlob * blob_%s = TableBlobAt( ctx, value.%s ); // *%s\n", f.Name, f.Name, blobWord(f))
		g.pf("        // A BYTE BUFFER RIDES AS A NODE INDEX too (docs/SPEC-TABLES.md §2.5,\n")
		g.pf("        // §3.1): the header and the index here, the bytes themselves as a\n")
		g.pf("        // record in the node table. Null is elided and a non-null blob always\n")
		g.pf("        // rides, even at length zero — null and empty are two values.\n")
		g.pf("        if ( blob_%s != NULL )\n        {\n", f.Name)
		g.pf("            uint64_t index_%s = 0;\n", f.Name)
		g.pf("            if ( !TableNumberingIndex( numbering, (const void *) blob_%s, index_%s ) ) { return -1; }\n", f.Name, f.Name)
		g.pf("            bytes += %s + TableLebBytes( index_%s );\n", g.hdrBytes(id), f.Name)
		g.pf("        }\n")
		if f.Required {
			g.pf("        else\n        {\n            bytes += %s + 1;\n        } // | required: null rides as index 0 (§2.3)\n", g.hdrBytes(id))
		}
		g.pf("    }\n")
	case f.Type.Pointer:
		t := f.Type.Name
		g.pf("    {\n")
		g.pf("        const %s * pointee_%s = %sAt( ctx, value.%s ); // *%s\n", t, f.Name, t, f.Name, t)
		g.pf("        // A POINTER RIDES AS A NODE INDEX (docs/SPEC-TABLES.md §3.1): the\n")
		g.pf("        // header and the index and nothing below it, because the pointee's\n")
		g.pf("        // body is in the node table and not here. NULL IS ELIDED — absence\n")
		g.pf("        // and null are one value — and a non-null pointer ALWAYS rides, even\n")
		g.pf("        // when its node's body is entirely default.\n")
		g.pf("        if ( pointee_%s != NULL )\n        {\n", f.Name)
		g.pf("            uint64_t index_%s = 0;\n", f.Name)
		g.pf("            if ( !TableNumberingIndex( numbering, (const void *) pointee_%s, index_%s ) ) { return -1; }\n", f.Name, f.Name)
		g.pf("            bytes += %s + TableLebBytes( index_%s );\n", g.hdrBytes(id), f.Name)
		g.pf("        }\n")
		if f.Required {
			g.pf("        else\n        {\n            bytes += %s + 1;\n        } // | required: null rides as index 0 (§2.3)\n", g.hdrBytes(id))
		}
		g.pf("    }\n")
	case f.Type.TextUnbounded():
		g.pf("    {\n        int32_t len_%s = 0;\n", f.Name)
		g.pf("        const char * text_%s = schema_table_text_at_( ctx, value.%s, len_%s );\n", f.Name, f.Name, f.Name)
		g.pf("        if ( text_%s == NULL ) { return -1; }\n", f.Name)
		if f.Required {
			g.pf("        if ( true ) { bytes += %s + %s; }\n", g.hdrBytes(id), framed(fmt.Sprintf("len_%s", f.Name)))
		} else {
			g.pf("        if ( len_%s > 0 ) { bytes += %s + %s; }\n", f.Name, g.hdrBytes(id), framed(fmt.Sprintf("len_%s", f.Name)))
		}
		g.pf("    }\n")
	case f.Type.Kind == ir.TString:
		g.storageAssert("    ", "value."+f.Name+"_length", f.Type.Size)
		g.pf("    if ( !TableUtf8Valid( (const uint8_t *) value.%s, (uint64_t) value.%s_length ) ) { return -1; } // well-formed, no zero byte (§2.13)\n", f.Name, f.Name)
		if f.Required {
			g.pf("    if ( true ) { bytes += %s + %s; } // %s (| required: always rides, empty included, §2.3)\n", g.hdrBytes(id), framed(fmt.Sprintf("value.%s_length", f.Name)), f.Name)
		} else {
			g.pf("    if ( %s ) { bytes += %s + %s; } // %s\n", g.lengthRidesTest(f), g.hdrBytes(id), framed(fmt.Sprintf("value.%s_length", f.Name)), f.Name)
		}
	case f.Type.Kind == ir.TBytes:
		g.storageAssert("    ", "value."+f.Name+"_length", f.Type.Size)
		if f.Required {
			g.pf("    if ( true ) // | required: the field always rides, empty included (§2.3)\n    {\n")
		} else {
			g.emitBytesDefaultLocal(f)
			g.pf("    if ( %s )\n    {\n", g.lengthRidesTest(f))
		}
		g.pf("        const int64_t body_%s = 1 + TableLebBytes( (uint64_t) value.%s_length ) + value.%s_length;\n", f.Name, f.Name, f.Name)
		g.pf("        bytes += %s + %s; // %s\n", g.hdrBytes(id), framed("body_"+f.Name), f.Name)
		g.pf("    }\n")
	case f.Array == ir.ArrayCounted:
		g.storageAssert("    ", "value."+f.Name+"_count", f.ArrayBound)
		g.countMinAssert("    ", f)
		if f.Required {
			g.pf("    if ( true ) // | required: the field always rides (§2.3)\n    {\n")
		} else {
			g.pf("    if ( %s )\n    {\n", g.countedRidesTest(f, "    ", "return -1;"))
		}
		g.pf("        const uint64_t ref_%s = %s;\n", f.Name, g.wireRef(id))
		g.pf("        int64_t body_%s = 0;\n", f.Name)
		g.emitArrayBodyMeasure(f, elemKind, "body_"+f.Name, fmt.Sprintf("value.%s_count", f.Name), "value."+f.Name+"[%s]", "        ", "return -1;", "")
		g.pf("        bytes += TableLebBytes( ref_%s ) + 1 + %s; // %s\n", f.Name, framed("body_"+f.Name), f.Name)
		g.pf("    }\n")
	case f.Array == ir.ArrayFixed && (kind == tkTable || kind == tkUnion):
		// a fixed array of tables always rides — position is identity there —
		// and a fixed array of unions holding only None is all-default and
		// elides, one set element making it ride whole (§3)
		g.pf("    {\n")
		guard := ""
		if kind == tkUnion {
			if f.Required {
				g.pf("        if ( true ) // | required: the field always rides (§2.3)\n        {\n")
			} else {
				g.pf("        bool any_%s = false;\n", f.Name)
				g.pf("        for ( int32_t i = 0; i < %d; i++ )\n        {\n            if ( value.%s[i].type != %sType::None )\n            {\n                any_%s = true;\n                break;\n            }\n        }\n", f.ArrayBound, f.Name, f.Type.Name, f.Name)
				g.pf("        if ( any_%s )\n        {\n", f.Name)
			}
			guard = "    "
		}
		g.pf("        %sconst uint64_t ref_%s = %s;\n", guard, f.Name, g.wireRef(id))
		g.pf("        %sint64_t body_%s = 0;\n", guard, f.Name)
		g.emitArrayBodyMeasure(f, elemKind, "body_"+f.Name, strconv.FormatInt(f.ArrayBound, 10), "value."+f.Name+"[%s]", "        "+guard, "return -1;", "")
		g.pf("        %sbytes += TableLebBytes( ref_%s ) + 1 + %s; // %s (fixed [%d])\n", guard, f.Name, framed("body_"+f.Name), f.Name, f.ArrayBound)
		if kind == tkUnion {
			g.pf("        }\n")
		}
		g.pf("    }\n")
	case f.Array == ir.ArrayFixed:
		g.pf("    {\n")
		if f.Required {
			g.pf("        if ( true ) // | required: the field always rides, all default included (§2.3)\n        {\n")
		} else {
			g.pf("        bool all_default_%s = true;\n", f.Name)
			g.pf("        for ( int32_t i = 0; i < %d; i++ )\n        {\n            if ( %s )\n            {\n                all_default_%s = false;\n                break;\n            }\n        }\n",
				f.ArrayBound, g.fieldDiffers(f, "value."+f.Name+"[i]"), f.Name)
			g.pf("        if ( !all_default_%s )\n        {\n", f.Name)
		}
		g.pf("            const uint64_t ref_%s = %s;\n", f.Name, g.wireRef(id))
		g.pf("            int64_t body_%s = 0;\n", f.Name)
		g.emitArrayBodyMeasure(f, elemKind, "body_"+f.Name, strconv.FormatInt(f.ArrayBound, 10), "value."+f.Name+"[%s]", "            ", "return -1;", "")
		g.pf("            bytes += TableLebBytes( ref_%s ) + 1 + %s; // %s\n", f.Name, framed("body_"+f.Name), f.Name)
		g.pf("        }\n    }\n")
	case kind == tkUnion:
		// AN ARM HEADER IS A FIELD HEADER (§3): the arm id reference, the arm's
		// KIND byte, L, then L bytes of arm payload — one framing for a field
		// and an arm alike
		un := f.Type.Ref.(*ir.Union)
		g.pf("    if ( value.%s.type != %sType::None ) // None elides — the absence of the field is the None\n    {\n", f.Name, un.Name)
		g.pf("        bytes += %s;\n", g.hdrBytes(id))
		g.emitUnionPayloadMeasure(f, "value."+f.Name, "bytes", "        ", "return -1;", "")
		g.pf("    }\n")
		if f.Required {
			g.pf("    else { bytes += %s + 1; } // | required: None rides as a 1-byte zero arm ref (§2.3)\n", g.hdrBytes(id))
		}
	case kind == tkTable:
		g.pf("    {\n")
		if f.Required {
			g.pf("        const uint64_t ref_%s = %s;\n", f.Name, g.wireRef(id))
			g.pf("        const int64_t body_%s = %s;\n", f.Name, g.measureCall(f, f.Type.Name, "value."+f.Name))
			g.pf("        if ( body_%s < 0 ) { return -1; }\n", f.Name)
			g.pf("        bytes += TableLebBytes( ref_%s ) + 1 + %s; // %s (| required: always rides, §2.3)\n", f.Name, framed("body_"+f.Name), f.Name)
		} else {
			g.pf("        const int32_t mark_%s = ids.count;\n", f.Name)
			g.pf("        const uint64_t ref_%s = %s;\n", f.Name, g.wireRef(id))
			g.pf("        const int64_t body_%s = %s;\n", f.Name, g.measureCall(f, f.Type.Name, "value."+f.Name))
			g.pf("        if ( body_%s < 0 ) { return -1; }\n", f.Name)
			g.pf("        if ( body_%s > 1 ) { bytes += TableLebBytes( ref_%s ) + 1 + %s; } // %s\n", f.Name, f.Name, framed("body_"+f.Name), f.Name)
			g.pf("        else\n        {\n            ids.truncate( mark_%s );\n        } // an all-default nested table elides, and costs no entry\n", f.Name)
		}
		g.pf("    }\n")
	case kind == tkEnum:
		if f.Required {
			g.pf("    if ( true ) // | required: the field always rides (§2.3)\n    {\n")
		} else {
			g.pf("    if ( value.%s != %s )\n    {\n", f.Name, g.fieldDefaultExpr(f))
		}
		g.pf("        if ( !TableEnumNamed( value.%s ) ) { return -1; } // no variant names this value\n", f.Name)
		g.emitDeprecatedVariantAssert(f, "value."+f.Name, "        ")
		g.pf("        const uint64_t ref_%s = %s;\n", f.Name, g.wireRef(id))
		g.pf("        uint64_t variant_%s = 0;\n", f.Name)
		g.pf("        if ( !TableEnumRef( ids, value.%s, variant_%s ) ) { return -1; }\n", f.Name, f.Name)
		g.pf("        bytes += TableLebBytes( ref_%s ) + 1 + TableLebBytes( variant_%s ); // %s: the variant's reference\n    }\n", f.Name, f.Name, f.Name)
	default:
		g.emitFloatCheck(kind, "value."+f.Name, "    ", "return -1;")
		g.emitRequiredRangeCheck(f, "value."+f.Name, "    ", "return -1;")
		if f.Required {
			g.pf("    if ( true ) { bytes += %s + %d; } // %s (| required: always rides, zero included, §2.3)\n", g.hdrBytes(id), width, f.Name)
		} else {
			g.pf("    if ( %s ) { bytes += %s + %d; } // %s\n", g.fieldDiffers(f, "value."+f.Name), g.hdrBytes(id), width, f.Name)
		}
	}
}

// emitUnionPayloadMeasure adds a SET union's payload to `into`: the arm id
// reference, the arm's kind byte, its L and its L bytes (docs/SPEC-TABLES.md
// §3). The caller has already established that the tag is not None.
func (g *tableGen) emitUnionPayloadMeasure(f *ir.Field, expr, into, ind, onBad, sfx string) {
	un := f.Type.Ref.(*ir.Union)
	body := "arm_payload" + sfx
	wasField := g.unionField
	g.unionField = f
	defer func() { g.unionField = wasField }()
	g.pf("%sswitch ( %s.type )\n%s{\n", ind, expr, ind)
	g.pf("%s    case %sType::None: break;\n", ind, un.Name)
	for ai, v := range un.Variants {
		g.noteRef(v.Type)
		g.pf("%s    case %sType::%s:\n%s    {\n", ind, un.Name, ir.GoExportName(v.Name), ind)
		g.pf("%s        int64_t %s = 0;\n", ind, body)
		g.pf("%s        const uint64_t arm_ref%s = %s;\n", ind, sfx, g.wireRef(ir.TableWireId(v.WireName())))
		g.inStep(strconv.Itoa(ai), func() { g.emitArmMeasure(v, expr, body, ind+"        ", onBad, sfx) })
		g.pf("%s        %s += TableLebBytes( arm_ref%s ) + 1 + %s;\n", ind, into, sfx, framed(body))
		g.pf("%s        break;\n%s    }\n", ind, ind)
	}
	g.pf("%s    default: %s // invalid tag — the write side refuses it too\n%s}\n", ind, onBad, ind)
}

// emitUnionElementMeasure adds one element of an ARRAY OF UNIONS to `into`
// (docs/SPEC-TABLES.md §2.6, §3): the single zero byte for None, and the arm
// header and payload for a set arm. A tag no arm names measures as -1, exactly
// as the write side refuses it.
func (g *tableGen) emitUnionElementMeasure(f *ir.Field, expr, into, ind, onBad, sfx string) {
	un := f.Type.Ref.(*ir.Union)
	g.pf("%sif ( %s.type == %sType::None ) { %s += 1; } // a None element is the zero reference in its place\n", ind, expr, un.Name, into)
	g.pf("%selse\n%s{\n", ind, ind)
	g.inElementStep(f, func() { g.emitUnionPayloadMeasure(f, expr, into, ind+"    ", onBad, sfx) })
	g.pf("%s}\n", ind)
}

// emitKeyedSlotRides emits the head of an enum-keyed array's per-slot loop
// (docs/SPEC-TABLES.md §2.4, §3.2). It elides a slot holding its default, refuses a
// slot whose value or whose KEY no variant names — a value with no wire
// identity is refused rather than silently renamed, the enum rule applied to
// slots — and leaves `key_ref` holding the slot's key REFERENCE. For a table
// element `elem_bytes` holds the measured body, so measure and save decide
// elision on the same number; for an enum element `element_ref` holds the
// resolved reference, and the save path writes THAT rather than resolving the
// same value twice.
//
// THE KEY'S REFERENCE IS INTERNED BEFORE THE ELEMENT'S IDS, because the key
// rides first, and a slot that turns out to elide undoes both.
func (g *tableGen) emitKeyedSlotRides(f *ir.Field, kind int, ind, onBad string) {
	// a KEYED slot's own index is the element index of the step (§6.6, §3.2)
	was := g.elemIndex
	g.elemIndex = "i"
	defer func() { g.elemIndex = was }()
	expr := g.keyedSlots("value.", f) + "[i]"
	if kind != tkTable {
		switch kind {
		case tkEnum:
			g.pf("%sif ( %s == %s ) { continue; } // a default slot elides\n", ind, expr, g.fieldDefaultExpr(f))
			g.emitIfBlock(ind, fmt.Sprintf("if ( !TableEnumNamed( %s ) )", expr), onBad, " // no variant names this value")
		default:
			g.emitFloatCheck(kind, expr, ind, onBad)
			g.pf("%sif ( %s ) { continue; } // a default slot elides\n", ind, g.fieldIsDefault(f, expr))
		}
	}
	if kind == tkTable {
		// only a TABLE element decides elision on a measured body, so only it
		// can intern a key that then has to be undone
		g.pf("%sconst int32_t slot_mark = ids.count;\n", ind)
	}
	g.pf("%suint64_t key_ref = 0;\n", ind)
	g.pf("%sif ( !TableEnumRef( ids, %s( i + 1 ), key_ref ) || key_ref == 0 ) { %s } // i is the STORAGE index; the key it holds is i + 1\n",
		ind, f.KeyEnum, onBad)
	switch kind {
	case tkTable:
		g.pf("%sconst int64_t elem_bytes = %s;\n", ind, g.measureCall(f, f.Type.Name, expr))
		g.emitIfBlock(ind, "if ( elem_bytes < 0 )", onBad, "")
		g.pf("%[1]sif ( elem_bytes <= 1 )\n%[1]s{\n%[1]s    ids.truncate( slot_mark );\n%[1]s    continue;\n%[1]s} // an all-default slot elides\n", ind)
	case tkEnum:
		g.pf("%suint64_t element_ref = 0;\n", ind)
		g.emitDeprecatedVariantAssert(f, expr, ind)
		g.emitIfBlock(ind, fmt.Sprintf("if ( !TableEnumRef( ids, %s, element_ref ) )", expr), onBad, "")
	}
}

// emitEnumElementCheckAt validates an enum ARRAY's elements before they ride: a
// value no variant names has no wire identity, so the value is refused rather
// than silently written as None (the union tag's rule, applied to enums). Its
// locals carry the `sfx` SUFFIX, which an ARM's elements need: an arm nests
// inside walks that already spell `i` (docs/SPEC-TABLES.md §2.6). `expr` may
// carry one %s, which takes the loop variable.
func (g *tableGen) emitEnumElementCheckAt(f *ir.Field, expr, count, ind, onBad, sfx string) {
	if enumRef(f) == nil {
		return
	}
	i := "named_i" + sfx
	if strings.Contains(expr, "%s") {
		expr = fmt.Sprintf(expr, i)
	}
	g.pf("%sfor ( int32_t %s = 0; %s < %s; %s++ ) // %s: every element must be nameable\n", ind, i, i, count, i, f.Name)
	g.pf("%s{\n%s    if ( !TableEnumNamed( %s ) ) { %s }\n%s}\n", ind, ind, expr, onBad, ind)
}

// ---- write / save ----

// The FIXED class's bodies are force-inlined and the VARIABLE-LENGTH class's
// are not, and the line between them is the one place a table's save/load call
// graph can hold a cycle. A fixed table has no pointer in its by-value closure,
// so its bodies nest by value and a cycle would make `sizeof` infinite — the
// graph is a DAG by construction and forcing it flat always terminates. A
// pointered body reaches its pointee through the depth-carrying template form
// (docs/SPEC-TABLES.md §3.1), which a self-referential declaration makes
// directly recursive, and a recursive always_inline is a compile error under
// gcc. So the switch that already separates the two classes is the guard.
func (g *tableGen) emitTableWrite(st *ir.Struct) {
	if g.isVar(st.Name) {
		// The ROOT's fields and the node table's field are fields of ONE body,
		// so the terminator is written by whoever knows the body is finished:
		// the wrapper below for a nested body, and the wire surface for a root
		// that still owes its node table (docs/SPEC-TABLES.md §3.1).
		g.pf("template <typename Ctx>\ninline bool %s( const Ctx & ctx, const TableNumbering & numbering, TableWriter & w, %s & ids, const %s & value%s )\n{\n",
			g.verb(st.Name, "SaveBodyFields"), g.idsType(), st.Name, g.retainParams())
		g.pf("    (void) ctx;\n    (void) numbering;\n")
	} else {
		g.pf("%s bool %s( TableWriter & w, %s & ids, const %s & value%s )\n{\n",
			tableInlineMacro(g.unit.Package), g.verb(st.Name, "SaveBody"), g.idsType(), st.Name, g.retainParams())
	}
	if len(st.Fields) == 0 {
		g.pf("    (void) value;\n    (void) ids; // empty type: presence is the payload\n")
	}
	guards := tableGuardExprs(st)
	for _, f := range st.Fields {
		if cond, guarded := guards[f.Name]; guarded {
			g.pf("    if ( %s )\n    {\n", cond)
			g.indent = "    "
			g.emitTableWriteField(f)
			g.indent = ""
			g.pf("    }\n")
			continue
		}
		g.emitTableWriteField(f)
	}
	if g.retain {
		// the RETAINED TAIL, and in a ROOT body it lands here rather than
		// after the node table: the order is the root's declared fields, then
		// the retained tail, then the node table (docs/SPEC-TABLES.md §6.6)
		g.pf("    if ( !TableRetainTailSave( retain, ids, w, path ) ) { return false; }\n")
	}
	if g.isVar(st.Name) {
		g.pf("    return !w.overflow;\n}\n\n")
		// the ordinary body: the fields, then the terminator. A nested body is
		// finished when its fields are, and only a ROOT owes a node table.
		g.pf("template <typename Ctx>\ninline bool %s( const Ctx & ctx, const TableNumbering & numbering, TableWriter & w, %s & ids, const %s & value%s )\n{\n",
			g.verb(st.Name, "SaveBody"), g.idsType(), st.Name, g.retainParams())
		if g.retain {
			g.pf("    if ( !%s( ctx, numbering, w, ids, value, retain, path ) ) { return false; }\n", g.verb(st.Name, "SaveBodyFields"))
		} else {
			g.pf("    if ( !%sSaveBodyFields( ctx, numbering, w, ids, value ) ) { return false; }\n", st.Name)
		}
		g.pf("    w.put8( 0 ); // the ZERO REFERENCE that ends the body\n")
		g.pf("    return !w.overflow;\n}\n\n")
		return
	}
	g.pf("    w.put8( 0 ); // the ZERO REFERENCE that ends the body\n")
	g.pf("    return !w.overflow;\n}\n\n")
}

// emitTableSave emits the buffer-level entry of the measure/save pair:
// <X>Save writes into a caller-provided buffer and returns the bytes written —
// exactly <X>Measure's answer — or -1 when the buffer is too small. No
// allocation anywhere: the caller owns the buffer, and the id table is a local
// sized by the unit's own closure.
func (g *tableGen) emitTableSave(st *ir.Struct) {
	if g.retain {
		return // the retain family's buffer-level entry is the ROOT's own (§6.6)
	}
	if g.isVar(st.Name) {
		return // a variable-length table's Save takes a builder or a region root
	}
	if st.IsMapEntry() {
		// a map's ENTRY is not a root (docs/SPEC-TABLES.md §2.8): it is
		// reached only through the map that generates it, so its walk is all
		// it carries and there is no buffer-level entry point to it
		return
	}
	g.pf("inline int64_t %sSave( const %s & value, uint8_t * buffer, int64_t capacity )\n{\n", st.Name, st.Name)
	// THE SEALED WRITE (docs/SPEC-TABLES.md §2.14, §3.4 THE FRAMING): the
	// writer's capacity is the caller's minus the four trailer bytes, so the
	// body can never consume the room the trailer needs; the seal then covers
	// every byte written, through the Go oracle's tableIntegritySeal
	// (internal/codegen/gotable/integrity.go).
	if st.Integrity != "" {
		g.pf("    TableWriter w( buffer, capacity < 4 ? 0 : capacity - 4 );\n")
	} else {
		g.pf("    TableWriter w( buffer, capacity );\n")
	}
	g.pf("    TableIds ids;\n")
	g.pf("    w.put8( kTableWireForm ); // the FORM BYTE is the whole header (§3)\n")
	g.pf("    if ( !%sSaveBody( w, ids, value ) || ids.overflow ) { return -1; }\n", st.Name)
	g.pf("    TableIdsWrite( w, ids ); // the ID TABLE is the last thing in the file\n")
	g.pf("    if ( w.overflow ) { return -1; }\n")
	if st.Integrity != "" {
		g.pf("    return schema_integrity_seal( buffer, w.offset );\n}\n\n")
	} else {
		g.pf("    return w.offset; // == %sMeasure( value )\n}\n\n", st.Name)
	}
}

// emitArrayBodyWrite writes one ARRAY BODY: the element kind byte, the count,
// and the elements at their own framing (docs/SPEC-TABLES.md §3).
func (g *tableGen) emitArrayBodyWrite(f *ir.Field, elemKind int, n, access, ind, sfx string) {
	i := "elem_i" + sfx
	was := g.elemIndex
	g.elemIndex = i
	defer func() { g.elemIndex = was }()
	g.pf("%[1]sw.put8( %[2]d );\n%[1]sw.putleb( (uint64_t) ( %[3]s ) );\n", ind, elemKind, n)
	g.pf("%sfor ( int32_t %s = 0; %s < %s; %s++ )\n%s{\n", ind, i, i, n, i, ind)
	g.emitTableWriteElement(f, elemKind, fmt.Sprintf(access, i), ind+"    ", sfx)
	g.pf("%s}\n", ind)
}

// openElemCache declares the SIZING LOOP'S SCRATCH for one measure-then-write
// pair over an array of TABLE elements, and answers a restore. Only that pair
// takes one: a table element is the only element kind whose length prefix is a
// measure, and the two loops have to stand in the same scope for the number to
// cross between them.
//
// THE RETAIN FAMILY TAKES NONE, deliberately. Its MeasureBodyRetain is not the
// pure length function the plain one is: TableRetainRecordWire fills each
// record's own scratch slots as it measures (internal/codegen/cpptable/
// retain.go:1108), so a measure there establishes state a later pass reads.
// The saving is not worth reasoning about that, and the retain family is not
// the profiled path.
func (g *tableGen) openElemCache(f *ir.Field, elemKind int, bound int64, ind, sfx string) func() {
	wasName, wasSlots, wasCovers := g.elemCache, g.elemCacheSlots, g.elemCacheCovers
	restore := func() { g.elemCache, g.elemCacheSlots, g.elemCacheCovers = wasName, wasSlots, wasCovers }
	if elemKind != tkTable || g.retain {
		g.elemCache, g.elemCacheSlots, g.elemCacheCovers = "", 0, false
		return restore
	}
	slots := int64(kElemCacheSlots)
	if bound > 0 && bound < slots {
		slots = bound
	}
	g.elemCache, g.elemCacheSlots = "elem_cache"+sfx, slots
	// a bounded field whose bound fits the cache has a slot for every element
	// it can hold (the count is held to the bound: a storage invariant)
	g.elemCacheCovers = bound > 0 && bound <= kElemCacheSlots
	g.pf("%s// %s: the sizing loop's per-element lengths, kept for the write loop\n", ind, f.Name)
	g.pf("%s// below — the element's own length prefix is the number the parent's\n", ind)
	g.pf("%s// body length was built from, so measuring it twice can only agree.\n", ind)
	g.pf("%[1]sint64_t %[2]s[%[3]d];\n", ind, g.elemCache, slots)
	return restore
}

// emitArrayField writes a whole array FIELD: the header, the body's own
// length — measured first, because a canonical LEB128 cannot be patched in
// place — and the body.
func (g *tableGen) emitArrayField(f *ir.Field, id uint64, elemKind int, n, access, ind string) {
	g.pf("%sconst uint64_t ref_%s = %s;\n", ind, f.Name, g.wireRef(id))
	g.pf("%sint64_t body_%s = 0;\n", ind, f.Name)
	// the count is bounded by the field's declared bound on every path that
	// reaches here — a counted array checks it as a storage invariant before
	// it measures, a fixed one IS the bound — so the cache need be no larger
	restore := g.openElemCache(f, elemKind, f.ArrayBound, ind, "")
	defer restore()
	g.emitArrayBodyMeasure(f, elemKind, "body_"+f.Name, n, access, ind, "return false;", "")
	g.pf("%[1]sw.header( ref_%[2]s, %[3]d );\n%[1]sw.putleb( (uint64_t) body_%[4]s ); // %[5]s\n", ind, f.Name, tkArray, f.Name, f.Name)
	g.emitArrayBodyWrite(f, elemKind, n, access, ind, "")
}

func (g *tableGen) emitTableWriteField(f *ir.Field) {
	if f.IsMap() {
		if f.Type.Optional {
			// `?map[K]V`: ABSENT writes nothing, PRESENT-EMPTY writes the field
			// header and the two-byte array body (docs/SPEC-TABLES.md §2.8;
			// internal/codegen/gotable/mappresence_test.go TestGoMapPresence)
			g.pf("    if ( value.%s_present ) // ?%s\n    {\n", f.Name, tableFieldTypeName(f))
			savedIndent := g.indent
			g.indent = savedIndent + "    "
			g.emitMapWriteField(f)
			g.indent = savedIndent
			g.pf("    }\n")
			return
		}
		g.emitMapWriteField(f)
		return
	}
	if f.IsList() {
		g.emitListWriteField(f)
		return
	}
	id := tableFieldWireId(f)
	kind := tableScalarKind(f)
	elemKind := kind
	if f.Type.Pointer && f.Array != ir.ArrayNone {
		elemKind = tkNodeIndex
	}
	if f.Type.Kind == ir.TNamed {
		g.noteRef(f.Type.Name)
	}
	switch {
	case f.Type.Optional:
		// present: the payload ALWAYS rides, all-default included — the
		// pointer's rule, and what makes ?T, *T and a plain nesting
		// wire-identical (docs/SPEC-TABLES.md §2.3, §3.1)
		g.pf("    if ( value.%s_present ) // ?%s\n    {\n", f.Name, tableFieldTypeName(f))
		switch {
		case f.Array != ir.ArrayNone:
			count := strconv.FormatInt(f.ArrayBound, 10)
			if f.Array == ir.ArrayCounted {
				g.storageAssert("        ", "value."+f.Name+"_count", f.ArrayBound)
				g.countMinAssert("        ", f)
				count = fmt.Sprintf("value.%s_count", f.Name)
			}
			g.emitArrayField(f, id, elemKind, count, "value."+f.Name+"[%s]", "        ")
		case kind == tkTable:
			g.pf("        const uint64_t ref_%s = %s;\n", f.Name, g.wireRef(id))
			g.pf("        const int64_t body_%s = %s;\n", f.Name, g.measureCall(f, f.Type.Name, "value."+f.Name))
			g.pf("        if ( body_%s < 0 ) return false; // storage invariant, refused as measure refuses it\n", f.Name)
			g.pf("        w.header( ref_%[1]s, %[2]d );\n        w.putleb( (uint64_t) body_%[3]s ); // %[4]s\n", f.Name, tkTable, f.Name, f.Name)
			g.pf("        if ( !%s ) return false;\n", g.saveCall(f, f.Type.Name, "value."+f.Name))
		case f.Type.TextUnbounded():
			g.pf("        int32_t len_%s = 0;\n", f.Name)
			g.pf("        const char * text_%s = schema_table_text_at_( ctx, value.%s, len_%s );\n", f.Name, f.Name, f.Name)
			g.pf("        if ( text_%s == NULL ) { return false; }\n", f.Name)
			g.pf("        w.header( %[1]s, %[2]d ); // %[3]s\n", g.wireRef(id), tkString, f.Name)
			g.pf("        w.putleb( (uint64_t) len_%s );\n", f.Name)
			g.pf("        w.raw( text_%s, len_%s );\n", f.Name, f.Name)
		case f.Type.Kind == ir.TString:
			g.storageAssert("        ", "value."+f.Name+"_length", f.Type.Size)
			g.pf("        if ( !TableUtf8Valid( (const uint8_t *) value.%s, (uint64_t) value.%s_length ) ) { return false; }\n", f.Name, f.Name)
			g.pf("        w.header( %[1]s, %[2]d ); // %[3]s\n", g.wireRef(id), tkString, f.Name)
			g.pf("        w.putleb( (uint64_t) value.%s_length );\n", f.Name)
			g.pf("        w.raw( value.%s, value.%s_length );\n", f.Name, f.Name)
		case kind == tkEnum:
			g.pf("        if ( !TableEnumNamed( value.%s ) ) { return false; }\n", f.Name)
			g.emitDeprecatedVariantAssert(f, "value."+f.Name, "        ")
			g.pf("        const uint64_t ref_%s = %s;\n", f.Name, g.wireRef(id))
			g.pf("        uint64_t variant_%s = 0;\n", f.Name)
			g.pf("        if ( !TableEnumRef( ids, value.%s, variant_%s ) ) { return false; }\n", f.Name, f.Name)
			g.pf("        w.header( ref_%[1]s, %[2]d );\n        w.putleb( variant_%[3]s ); // %[4]s\n", f.Name, tkEnum, f.Name, f.Name)
		default:
			g.pf("        w.header( %[1]s, %[2]d ); // %[3]s\n", g.wireRef(id), kind, f.Name)
			g.emitTableWriteElement(f, kind, "value."+f.Name, "        ", "")
		}
		g.pf("    }\n")
	case f.KeyEnum != "":
		// the slots ride KEYED: (key reference, L, element) triples, counted
		// like any array's elements. Two passes so the count and the body's
		// length are known before the header rides, and so measure and save
		// agree byte for byte.
		g.pf("    {\n")
		g.pf("        const int32_t mark_%s = ids.count;\n", f.Name)
		g.pf("        const uint64_t ref_%s = %s;\n", f.Name, g.wireRef(id))
		g.pf("        int64_t pairs_%s = 0, body_%s = 0;\n", f.Name, f.Name)
		g.pf("        for ( int32_t i = 0; i < %d; i++ ) // [%s]: every stored slot is a named variant's\n        {\n", f.ArrayBound, f.KeyEnum)
		g.emitKeyedSlotRides(f, kind, "            ", "return false;")
		switch kind {
		case tkTable:
			g.pf("            pairs_%[1]s++;\n            body_%[2]s += TableLebBytes( key_ref ) + %[3]s;\n", f.Name, f.Name, framed("elem_bytes"))
		case tkEnum:
			g.pf("            pairs_%[1]s++;\n            body_%[2]s += TableLebBytes( key_ref ) + %[3]s;\n", f.Name, f.Name, framed("TableLebBytes( element_ref )"))
		default:
			g.pf("            pairs_%[1]s++;\n            body_%[2]s += TableLebBytes( key_ref ) + TableLebBytes( %[3]d ) + %[4]d;\n", f.Name, f.Name, tableKindWidth(kind), tableKindWidth(kind))
		}
		g.pf("        }\n")
		if f.Required {
			g.pf("        if ( true ) // | required: the field always rides (§2.3)\n        {\n")
		} else {
			g.pf("        if ( pairs_%s > 0 )\n        {\n", f.Name)
		}
		g.pf("            // KIND 16, not 14: a keyed body and a positional one are\n")
		g.pf("            // incompatible, so a reader of the other kind must see a kind\n")
		g.pf("            // mismatch and skip, never misdecode (docs/SPEC-TABLES.md §3.2)\n")
		g.pf("            const int64_t whole_%s = 1 + TableLebBytes( (uint64_t) pairs_%s ) + body_%s;\n", f.Name, f.Name, f.Name)
		g.pf("            w.header( ref_%[1]s, %[2]d );\n            w.putleb( (uint64_t) whole_%[3]s ); // %[4]s (keyed by %[5]s)\n", f.Name, tkKeyed, f.Name, f.Name, f.KeyEnum)
		g.pf("            w.put8( %[1]d );\n            w.putleb( (uint64_t) pairs_%[2]s );\n", ir.TableWireElemKind(f), f.Name)
		g.pf("            // ASCENDING BY VARIANT ORDINAL, which is slot order — this\n")
		g.pf("            // writer's choice, and a reader must not rely on it: every\n")
		g.pf("            // slot is found by its key (docs/SPEC-TABLES.md §3.2)\n")
		g.pf("            for ( int32_t i = 0; i < %d; i++ )\n            {\n", f.ArrayBound)
		g.emitKeyedSlotRides(f, kind, "                ", "return false;")
		g.pf("                w.putleb( key_ref ); // the slot's VARIANT reference, not its position\n")
		switch kind {
		case tkTable:
			g.pf("                w.putleb( (uint64_t) elem_bytes );\n")
			g.inStep("i", func() {
				g.pf("                if ( !%s ) return false;\n", g.saveCall(f, f.Type.Name, g.keyedSlots("value.", f)+"[i]"))
			})
		case tkEnum:
			// the slot's reference is already resolved above, like key_ref:
			// writing it here rather than resolving the same value twice
			g.pf("                w.putleb( TableLebBytes( element_ref ) );\n                w.putleb( element_ref );\n")
		default:
			g.pf("                w.putleb( %d );\n", tableKindWidth(kind))
			g.emitTableWriteElement(f, kind, g.keyedSlots("value.", f)+"[i]", "                ", "")
		}
		g.pf("            }\n")
		g.pf("        }\n")
		g.pf("        else\n        {\n            ids.truncate( mark_%s );\n        } // an ELIDED field costs nothing in the id table either\n", f.Name)
		g.pf("    }\n")
	case f.Type.Pointer && f.Array != ir.ArrayNone:
		// an ARRAY OF POINTERS (§2.1, §3.1): the array framing with element kind
		// 17, one node index per slot, null as 0. A counted array rides its live
		// slots when it has any; a fixed one rides whole when any slot is non-null.
		count := strconv.FormatInt(f.ArrayBound, 10)
		ind := "        "
		if f.Array == ir.ArrayCounted {
			count = fmt.Sprintf("value.%s_count", f.Name)
			g.storageAssert("    ", "value."+f.Name+"_count", f.ArrayBound)
			g.countMinAssert("    ", f)
			if f.Required {
				g.pf("    if ( true ) // | required: the field always rides (§2.3)\n    {\n")
			} else {
				g.pf("    if ( %s )\n    {\n", g.countedRidesTest(f, "    ", "return false;"))
			}
		} else {
			g.pf("    {\n")
			if f.Required {
				g.pf("        if ( true ) // | required: the field always rides (§2.3)\n        {\n")
			} else {
				g.pf("        bool any_%s = false;\n", f.Name)
				g.pf("        for ( int32_t i = 0; i < %d; i++ )\n        {\n            if ( %sAt( ctx, value.%s[i] ) != NULL )\n            {\n                any_%s = true;\n                break;\n            }\n        }\n", f.ArrayBound, f.Type.Name, f.Name, f.Name)
				g.pf("        if ( any_%s )\n        {\n", f.Name)
			}
			ind = "            "
		}
		g.emitArrayField(f, id, tkNodeIndex, count, "value."+f.Name+"[%s]", ind)
		if f.Array == ir.ArrayFixed {
			g.pf("        }\n")
		}
		g.pf("    }\n")
	case f.Type.Blob():
		g.pf("    {\n")
		g.pf("        const TableBlob * blob_%s = TableBlobAt( ctx, value.%s ); // *%s\n", f.Name, f.Name, blobWord(f))
		g.pf("        if ( blob_%s != NULL )\n        {\n", f.Name)
		g.pf("            uint64_t index_%s = 0;\n", f.Name)
		g.pf("            if ( !TableNumberingIndex( numbering, (const void *) blob_%s, index_%s ) ) { return false; }\n", f.Name, f.Name)
		g.pf("            w.header( %s, %d ); // %s — a NODE INDEX into the flat node table\n", g.wireRef(id), tkNodeIndex, f.Name)
		g.pf("            w.putleb( index_%s );\n", f.Name)
		g.pf("        }\n")
		if f.Required {
			g.pf("        else\n        {\n            w.header( %s, %d );\n            w.putleb( 0 );\n        } // | required: null rides as index 0 (§2.3)\n", g.wireRef(id), tkNodeIndex)
		}
		g.pf("    }\n")
	case f.Type.Pointer:
		t := f.Type.Name
		g.pf("    {\n")
		g.pf("        const %s * pointee_%s = %sAt( ctx, value.%s ); // *%s\n", t, f.Name, t, f.Name, t)
		g.pf("        if ( pointee_%s != NULL )\n        {\n", f.Name)
		g.pf("            uint64_t index_%s = 0;\n", f.Name)
		g.pf("            if ( !TableNumberingIndex( numbering, (const void *) pointee_%s, index_%s ) ) { return false; }\n", f.Name, f.Name)
		g.pf("            w.header( %s, %d ); // %s — a NODE INDEX into the flat node table\n", g.wireRef(id), tkNodeIndex, f.Name)
		g.pf("            w.putleb( index_%s );\n", f.Name)
		g.pf("        }\n")
		if f.Required {
			g.pf("        else\n        {\n            w.header( %s, %d );\n            w.putleb( 0 );\n        } // | required: null rides as index 0 (§2.3)\n", g.wireRef(id), tkNodeIndex)
		}
		g.pf("    }\n")
	case f.Type.TextUnbounded():
		g.pf("    {\n        int32_t len_%s = 0;\n", f.Name)
		g.pf("        const char * text_%s = schema_table_text_at_( ctx, value.%s, len_%s );\n", f.Name, f.Name, f.Name)
		g.pf("        if ( text_%s == NULL ) { return false; }\n", f.Name)
		if f.Required {
			g.pf("        if ( true )\n        {\n")
		} else {
			g.pf("        if ( len_%s > 0 )\n        {\n", f.Name)
		}
		g.pf("            w.header( %[1]s, %[2]d ); // %[3]s\n", g.wireRef(id), tkString, f.Name)
		g.pf("            w.putleb( (uint64_t) len_%s );\n", f.Name)
		g.pf("            w.raw( text_%s, len_%s );\n        }\n    }\n", f.Name, f.Name)
	case f.Type.Kind == ir.TString:
		g.storageAssert("    ", "value."+f.Name+"_length", f.Type.Size)
		g.pf("    if ( !TableUtf8Valid( (const uint8_t *) value.%s, (uint64_t) value.%s_length ) ) { return false; }\n", f.Name, f.Name)
		if f.Required {
			g.pf("    if ( true ) // | required: the field always rides, empty included (§2.3)\n    {\n")
		} else {
			g.pf("    if ( %s )\n    {\n", g.lengthRidesTest(f))
		}
		g.pf("        w.header( %[1]s, %[2]d ); // %[3]s\n", g.wireRef(id), tkString, f.Name)
		g.pf("        w.putleb( (uint64_t) value.%s_length );\n", f.Name)
		g.pf("        w.raw( value.%s, value.%s_length );\n    }\n", f.Name, f.Name)
	case f.Type.Kind == ir.TBytes:
		g.storageAssert("    ", "value."+f.Name+"_length", f.Type.Size)
		if f.Required {
			g.pf("    if ( true ) // | required: the field always rides, empty included (§2.3)\n    {\n")
		} else {
			g.emitBytesDefaultLocal(f)
			g.pf("    if ( %s )\n    {\n", g.lengthRidesTest(f))
		}
		g.pf("        const int64_t body_%s = 1 + TableLebBytes( (uint64_t) value.%s_length ) + value.%s_length;\n", f.Name, f.Name, f.Name)
		g.pf("        w.header( %[1]s, %[2]d ); // %[3]s\n", g.wireRef(id), tkArray, f.Name)
		g.pf("        w.putleb( (uint64_t) body_%s );\n", f.Name)
		g.pf("        w.put8( %[1]d );\n        w.putleb( (uint64_t) value.%[2]s_length );\n", tkU8, f.Name)
		g.pf("        w.raw( value.%s, value.%s_length );\n    }\n", f.Name, f.Name)
	case f.Array == ir.ArrayCounted:
		g.storageAssert("    ", "value."+f.Name+"_count", f.ArrayBound)
		g.countMinAssert("    ", f)
		if f.Required {
			g.pf("    if ( true ) // | required: the field always rides (§2.3)\n    {\n")
		} else {
			g.pf("    if ( %s )\n    {\n", g.countedRidesTest(f, "    ", "return false;"))
		}
		g.emitArrayField(f, id, elemKind, fmt.Sprintf("value.%s_count", f.Name), "value."+f.Name+"[%s]", "        ")
		g.pf("    }\n")
	case f.Array == ir.ArrayFixed && kind == tkTable:
		// fixed arrays of tables always ride — position is identity there, so
		// no element-default compare can elide one
		g.pf("    {\n")
		g.emitArrayField(f, id, elemKind, strconv.FormatInt(f.ArrayBound, 10), "value."+f.Name+"[%s]", "        ")
		g.pf("    }\n")
	case f.Array == ir.ArrayFixed && kind == tkUnion:
		// a fixed array of unions is positional too: all None elides, and one
		// set element makes every element ride in its place (§2.6, §3)
		g.pf("    {\n")
		if f.Required {
			g.pf("        if ( true ) // | required: the field always rides (§2.3)\n        {\n")
		} else {
			g.pf("        bool any_%s = false;\n", f.Name)
			g.pf("        for ( int32_t i = 0; i < %d; i++ )\n        {\n            if ( value.%s[i].type != %sType::None )\n            {\n                any_%s = true;\n                break;\n            }\n        }\n", f.ArrayBound, f.Name, f.Type.Name, f.Name)
			g.pf("        if ( any_%s )\n        {\n", f.Name)
		}
		g.emitArrayField(f, id, elemKind, strconv.FormatInt(f.ArrayBound, 10), "value."+f.Name+"[%s]", "            ")
		g.pf("        }\n    }\n")
	case f.Array == ir.ArrayFixed:
		// fixed arrays are positional; an all-default array elides entirely
		// (parity with the reader's prefill)
		g.pf("    {\n")
		if f.Required {
			g.pf("        if ( true ) // | required: the field always rides, all default included (§2.3)\n        {\n")
		} else {
			g.pf("        bool all_default_%s = true;\n", f.Name)
			g.pf("        for ( int32_t i = 0; i < %d; i++ )\n        {\n            if ( %s )\n            {\n                all_default_%s = false;\n                break;\n            }\n        }\n",
				f.ArrayBound, g.fieldDiffers(f, "value."+f.Name+"[i]"), f.Name)
			g.pf("        if ( !all_default_%s )\n        {\n", f.Name)
		}
		g.emitArrayField(f, id, elemKind, strconv.FormatInt(f.ArrayBound, 10), "value."+f.Name+"[%s]", "            ")
		g.pf("        }\n    }\n")
	case kind == tkUnion:
		un := f.Type.Ref.(*ir.Union)
		for _, v := range un.Variants {
			g.noteRef(v.Type)
		}
		g.pf("    if ( value.%s.type != %sType::None )\n    {\n", f.Name, un.Name)
		g.pf("        w.header( %[1]s, %[2]d ); // %[3]s\n", g.wireRef(id), tkUnion, f.Name)
		g.emitUnionPayloadSave(f, "value."+f.Name, "        ", "return false;", "")
		g.pf("    }\n")
		if f.Required {
			g.pf("    else { w.header( %s, %d ); w.putleb( 0 ); } // | required: None rides as a 1-byte zero arm ref (§2.3)\n", g.wireRef(id), tkUnion)
		}
	case kind == tkTable:
		// elision is decided BEFORE any byte is emitted: measuring first
		// keeps an all-default nested field from touching the buffer at all,
		// so saving into a buffer of exactly TableMeasure's size never
		// trips overflow on transient header bytes
		g.pf("    {\n")
		if f.Required {
			g.pf("        const uint64_t ref_%s = %s;\n", f.Name, g.wireRef(id))
			g.pf("        const int64_t body_%s = %s;\n", f.Name, g.measureCall(f, f.Type.Name, "value."+f.Name))
			g.pf("        if ( body_%s < 0 ) return false; // storage invariant, refused as measure refuses it\n", f.Name)
			g.pf("        w.header( ref_%[1]s, %[2]d );\n        w.putleb( (uint64_t) body_%[3]s ); // %[4]s (| required: always rides, §2.3)\n", f.Name, tkTable, f.Name, f.Name)
			g.pf("        if ( !%s ) return false;\n", g.saveCall(f, f.Type.Name, "value."+f.Name))
		} else {
			g.pf("        const int32_t mark_%s = ids.count;\n", f.Name)
			g.pf("        const uint64_t ref_%s = %s;\n", f.Name, g.wireRef(id))
			g.pf("        const int64_t body_%s = %s;\n", f.Name, g.measureCall(f, f.Type.Name, "value."+f.Name))
			g.pf("        if ( body_%s < 0 ) return false; // storage invariant, refused as measure refuses it\n", f.Name)
			g.pf("        if ( body_%s > 1 ) // all-default nested elides\n        {\n", f.Name)
			g.pf("            w.header( ref_%[1]s, %[2]d );\n            w.putleb( (uint64_t) body_%[3]s ); // %[4]s\n", f.Name, tkTable, f.Name, f.Name)
			g.pf("            if ( !%s ) return false;\n", g.saveCall(f, f.Type.Name, "value."+f.Name))
			g.pf("        }\n")
			g.pf("        else\n        {\n            ids.truncate( mark_%s );\n        }\n", f.Name)
		}
		g.pf("    }\n")
	case kind == tkEnum:
		// the reference is resolved BEFORE the header rides: a value no variant
		// names has no wire identity, and the write refuses it rather than
		// writing None over it
		if f.Required {
			g.pf("    if ( true ) // | required: the field always rides (§2.3)\n    {\n")
		} else {
			g.pf("    if ( value.%s != %s )\n    {\n", f.Name, g.fieldDefaultExpr(f))
		}
		g.pf("        if ( !TableEnumNamed( value.%s ) ) { return false; }\n", f.Name)
		g.emitDeprecatedVariantAssert(f, "value."+f.Name, "        ")
		g.pf("        const uint64_t ref_%s = %s;\n", f.Name, g.wireRef(id))
		g.pf("        uint64_t variant_%s = 0;\n", f.Name)
		g.pf("        if ( !TableEnumRef( ids, value.%s, variant_%s ) ) { return false; }\n", f.Name, f.Name)
		g.pf("        w.header( ref_%s, %d );\n        w.putleb( variant_%s ); // %s\n    }\n", f.Name, tkEnum, f.Name, f.Name)
	default:
		if f.Required {
			g.pf("    if ( true ) // | required: the field always rides, zero included (§2.3)\n    {\n")
		} else {
			g.pf("    if ( %s )\n    {\n", g.fieldDiffers(f, "value."+f.Name))
		}
		g.pf("        w.header( %[1]s, %[2]d ); // %[3]s\n", g.wireRef(id), kind, f.Name)
		g.emitTableWriteElement(f, kind, "value."+f.Name, "        ", "")
		g.pf("    }\n")
	}
}

// emitUnionPayloadSave writes a SET union's payload: the ARM HEADER — the arm
// id reference, the arm's KIND byte and its `L` — then the arm's payload
// (docs/SPEC-TABLES.md §3). The length is measured before it rides, because a
// canonical LEB128 cannot be patched in place.
func (g *tableGen) emitUnionPayloadSave(f *ir.Field, expr, ind, onBad, sfx string) {
	un := f.Type.Ref.(*ir.Union)
	body := "arm_payload" + sfx
	wasField := g.unionField
	g.unionField = f
	defer func() { g.unionField = wasField }()
	g.pf("%sswitch ( %s.type )\n%s{\n", ind, expr, ind)
	for ai, v := range un.Variants {
		g.noteRef(v.Type)
		g.pf("%s    case %sType::%s:\n%s    {\n", ind, un.Name, ir.GoExportName(v.Name), ind)
		g.pf("%s        const uint64_t arm_ref%s = %s;\n", ind, sfx, g.wireRef(ir.TableWireId(v.WireName())))
		g.pf("%s        int64_t %s = 0;\n", ind, body)
		g.inStep(strconv.Itoa(ai), func() { g.emitArmMeasure(v, expr, body, ind+"        ", onBad, sfx) })
		g.pf("%[1]s        w.header( arm_ref%[2]s, %[3]d );\n%[1]s        w.putleb( (uint64_t) %[4]s ); // %[5]s\n", ind, sfx, armWireKind(v), body, v.Name)
		g.inStep(strconv.Itoa(ai), func() { g.emitArmSave(v, expr, ind+"        ", onBad, sfx) })
		g.pf("%s        break;\n%s    }\n", ind, ind)
	}
	g.pf("%s    default: %s // write validates the tag before it rides\n%s}\n", ind, onBad, ind)
}

func (g *tableGen) emitTableWriteElement(f *ir.Field, kind int, expr, ind, sfx string) {
	switch kind {
	case tkEnum:
		g.pf("%s{\n%s    uint64_t element_ref%s = 0;\n", ind, ind, sfx)
		g.emitDeprecatedVariantAssert(f, expr, ind+"    ")
		g.pf("%s    if ( !TableEnumRef( ids, %s, element_ref%s ) ) { return false; }\n", ind, expr, sfx)
		g.pf("%s    w.putleb( element_ref%s );\n%s}\n", ind, sfx, ind)
	case tkBool:
		g.pf("%sw.put8( %s ? 1 : 0 );\n", ind, expr)
	case tkF32:
		// A NaN OR AN INFINITY IS REFUSED, NEVER WRITTEN (docs/SPEC-TABLES.md §3.3)
		g.pf("%sif ( !TableFloatFinite( %s ) ) { return false; } // a NaN or an infinity is refused (§3.3)\n", ind, expr)
		g.emitRequiredRangeCheck(f, expr, ind, "return false;")
		g.pf("%sw.put32( %s( %s ) );\n", ind, storedFloatBits(f, "table_float_to_bits"), expr)
	case tkF64:
		g.pf("%sif ( !TableFloatFinite( %s ) ) { return false; } // a NaN or an infinity is refused (§3.3)\n", ind, expr)
		g.emitRequiredRangeCheck(f, expr, ind, "return false;")
		g.pf("%sw.put64( %s( %s ) );\n", ind, storedFloatBits(f, "table_double_to_bits"), expr)
	case tkString:
		g.pf("%s{\n", ind)
		if ir.TextListUnbounded(f) {
			g.pf("%s    int32_t elem_len%s = 0;\n", ind, sfx)
			g.pf("%s    const char * elem_text%s = schema_table_text_at_( ctx, ( %s ).value, elem_len%s );\n", ind, sfx, expr, sfx)
			g.pf("%s    if ( elem_text%s == NULL ) { return false; }\n", ind, sfx)
			g.pf("%s    w.putleb( (uint64_t) elem_len%s );\n", ind, sfx)
			g.pf("%s    w.raw( elem_text%s, elem_len%s );\n", ind, sfx, sfx)
		} else {
			m := ir.TextListValue(f).Type.Size
			g.storageAssert(ind+"    ", "( "+expr+" ).value_length", m)
			g.pf("%s    if ( !TableUtf8Valid( (const uint8_t *) ( %s ).value, (uint64_t) ( %s ).value_length ) ) { return false; }\n", ind, expr, expr)
			g.pf("%s    w.putleb( (uint64_t) ( %s ).value_length );\n", ind, expr)
			g.pf("%s    w.raw( ( %s ).value, ( %s ).value_length );\n", ind, expr, expr)
		}
		g.pf("%s}\n", ind)
	case tkTable:
		g.pf("%s{\n", ind)
		switch {
		case g.elemCache != "" && g.elemCacheCovers:
			// THE SIZING LOOP ABOVE ALREADY MEASURED THIS ELEMENT, and the
			// cache has a slot for every element the field can hold, so the
			// length comes from the cache alone. No fallback is emitted: a
			// fallback past the last slot is dead code that indexes the
			// field's storage at its bound, and gcc's -Warray-bounds reads it
			// as an access one past the end once NDEBUG drops the storage
			// assert (docs/SPEC-TABLES.md §13.9).
			g.pf("%s    const int64_t elem_len%s = %s[%s];\n", ind, sfx, g.elemCache, g.elemIndex)
		case g.elemCache != "":
			// THE SIZING LOOP ABOVE ALREADY MEASURED THIS ELEMENT, and its
			// answer is what the parent's body length was built from — so it
			// is also the only length prefix that can agree with it. Above the
			// cache's last slot the element is measured again, which is what
			// every element did before this cache existed.
			g.pf("%s    const int64_t elem_len%s = %s < %d ? %s[%s] : %s;\n",
				ind, sfx, g.elemIndex, g.elemCacheSlots, g.elemCache, g.elemIndex,
				g.measureCall(f, f.Type.Name, expr))
		default:
			g.pf("%s    const int64_t elem_len%s = %s;\n", ind, sfx, g.measureCall(f, f.Type.Name, expr))
		}
		g.pf("%s    if ( elem_len%s < 0 ) return false;\n", ind, sfx)
		g.pf("%s    w.putleb( (uint64_t) elem_len%s );\n", ind, sfx)
		g.pf("%s    if ( !%s ) return false;\n%s}\n", ind, g.saveCall(f, f.Type.Name, expr), ind)
	case tkUnion:
		// one element of an array of unions: an ARM HEADER in its place, and
		// None is the single zero reference (§3)
		un := f.Type.Ref.(*ir.Union)
		g.pf("%sif ( %s.type == %sType::None ) { w.putleb( 0 ); } // a None element rides in its place\n", ind, expr, un.Name)
		g.pf("%selse\n%s{\n", ind, ind)
		g.inElementStep(f, func() { g.emitUnionPayloadSave(f, expr, ind+"    ", "return false;", sfx+"u") })
		g.pf("%s}\n", ind)
	case tkNodeIndex:
		// one slot of an array of pointers: its node index, null as 0 (§3.1)
		g.pf("%s{\n%s    const %s * slot_pointee%s = %sAt( ctx, %s );\n", ind, ind, f.Type.Name, sfx, f.Type.Name, expr)
		g.pf("%s    uint64_t slot_index%s = 0;\n", ind, sfx)
		g.pf("%s    if ( slot_pointee%s != NULL && !TableNumberingIndex( numbering, (const void *) slot_pointee%s, slot_index%s ) ) { return false; }\n", ind, sfx, sfx, sfx)
		g.pf("%s    w.putleb( slot_index%s );\n%s}\n", ind, sfx, ind)
	default:
		g.emitRequiredRangeCheck(f, expr, ind, "return false;")
		width := tableKindWidth(kind)
		if width == 16 {
			// the two lanes of the raw value, low half first — the type
			// wire's own order (docs/SPEC-TABLES.md §3); the unsigned
			// conversion is bit-preserving for the signed kinds
			g.pf("%[1]s{\n%[1]s    serialize::uint128_t raw_v%[2]s = serialize::uint128_t( %[3]s );\n%[1]s    w.put128( uint64_t( raw_v%[4]s ), uint64_t( raw_v%[5]s >> 64 ) );\n%[1]s}\n", ind, sfx, expr, sfx, sfx)
			return
		}
		cast := fmt.Sprintf("uint%d_t", width*8)
		g.pf("%sw.%s( %s( %s ) );\n", ind, tablePut(width), cast, expr)
	}
}

// ---- read ----

func (g *tableGen) emitTableRead(st *ir.Struct) {
	if g.isVar(st.Name) {
		g.pf("inline bool %s( TableReader & r, const TableNodeMap & nodes, %s & value%s )\n{\n",
			g.verb(st.Name, "LoadBody"), st.Name, g.retainParams())
		g.pf("    (void) nodes;\n")
	} else {
		g.pf("%s bool %s( TableReader & r, %s & value%s )\n{\n",
			tableInlineMacro(g.unit.Package), g.verb(st.Name, "LoadBody"), st.Name, g.retainParams())
	}
	// `<T>Reset`, NOT `value = T{}` and not `new ( &value ) T{}`: assignment
	// materializes a temporary, and generated types can be large — a stack
	// bomb on worker threads — while a whole-object value-init costs cl
	// O(bytes) to COMPILE (#320). Reset applies the same declared defaults in
	// place, with neither cost.
	g.emitLoadRefusal(st.Name, "    ")
	g.pf("    %sReset( value ); // prefill declared defaults in place, then overlay\n", st.Name)
	if g.retain {
		g.pf("    // A RETAINED RECORD DIES WITH THE BODY OCCURRENCE THAT CARRIED IT\n")
		g.pf("    // (docs/SPEC-TABLES.md §6.6): this body is being established, so\n")
		g.pf("    // whatever an earlier occurrence of it left is discarded before the\n")
		g.pf("    // winning one is read. The discard moves neither counter.\n")
		g.pf("    TableRetainDiscardBody( retain, path );\n")
	}
	// `| required` (docs/SPEC-TABLES.md §2.3; oracle internal/codegen/gotable/
	// read.go): each required field gets a seen flag, set when its id rides,
	// and a body that ends without one is refused with missing_required
	// naming the fields. A required field inside an if guard is demanded only
	// while its guard holds — with the branch off it is absent and no
	// refusal is owed (§2.3, §3).
	reqGuards := tableGuardExprs(st)
	var req []*ir.Field
	var reqGuard []string
	for _, f := range st.Fields {
		if f.Required {
			req = append(req, f)
			reqGuard = append(reqGuard, reqGuards[f.Name])
		}
	}
	reqIdx := map[*ir.Field]int{}
	for i, f := range req {
		reqIdx[f] = i
		g.pf("    bool req_seen_%d = false;\n", i)
	}
	if g.unitHasRequired() {
		// Counted from this body's start, so a report the caller reuses does
		// not refuse a clean record for an earlier read's missing field.
		g.pf("    const int32_t missing_before = r.report->missing_required;\n")
	}
	g.pf("    for ( ;; )\n    {\n")
	g.pf("        uint64_t field_ref = 0;\n")
	g.pf("        if ( !r.getleb( field_ref ) )\n        {\n            r.report->damaged = true;\n            return false;\n        }\n")
	g.pf("        if ( field_ref == 0 )\n        {\n")
	if len(req) > 0 {
		var conds []string
		for i := range req {
			c := fmt.Sprintf("!req_seen_%d", i)
			if reqGuard[i] != "" {
				c = fmt.Sprintf("( !req_seen_%d && ( %s ) )", i, reqGuard[i])
			}
			conds = append(conds, c)
		}
		g.pf("            if ( %s )\n            {\n", strings.Join(conds, " || "))
		g.pf("                r.report->missing_required++;\n")
		g.pf("                bool first = r.report->missing_required_fields[0] == 0;\n")
		for i, f := range req {
			if reqGuard[i] != "" {
				g.pf("                if ( !req_seen_%[1]d && ( %[2]s ) )\n                {\n                    if ( !first && strlen( r.report->missing_required_fields ) + 2 + %[3]d < sizeof( r.report->missing_required_fields ) ) { TableAppendText( r.report->missing_required_fields, \", \" ); }\n                    if ( strlen( r.report->missing_required_fields ) + %[4]d < sizeof( r.report->missing_required_fields ) ) { TableAppendText( r.report->missing_required_fields, \"%[5]s\" ); }\n                    first = false;\n                }\n", i, reqGuard[i], len(f.Name), len(f.Name), f.Name)
			} else {
				g.pf("                if ( !req_seen_%[1]d )\n                {\n                    if ( !first && strlen( r.report->missing_required_fields ) + 2 + %[2]d < sizeof( r.report->missing_required_fields ) ) { TableAppendText( r.report->missing_required_fields, \", \" ); }\n                    if ( strlen( r.report->missing_required_fields ) + %[3]d < sizeof( r.report->missing_required_fields ) ) { TableAppendText( r.report->missing_required_fields, \"%[4]s\" ); }\n                    first = false;\n                }\n", i, len(f.Name), len(f.Name), f.Name)
			}
		}
		g.pf("                return false;\n            }\n")
	}
	if g.unitHasRequired() {
		g.pf("            return r.report->missing_required == missing_before;\n")
	} else {
		g.pf("            return true;\n")
	}
	g.pf("        }\n")
	g.pf("        if ( r.ids == NULL || field_ref > (uint64_t) r.ids->count )\n        {\n            r.report->damaged = true;\n            return false;\n        } // a reference ABOVE the entry count\n")
	g.pf("        const uint64_t field_id = r.ids->at( field_ref );\n")
	g.pf("        if ( !r.has( 1 ) )\n        {\n            r.report->damaged = true;\n            return false;\n        }\n")
	g.pf("        uint8_t kind = r.get8();\n")
	g.pf("        if ( ( field_id == kTableNodeTableFieldId && r.nested ) || field_id == kTableBuildVersionFieldId || field_id == kTableMessageVocabularyFieldId )\n        {\n")
	g.pf("            // A RESERVED ID IN ANY BODY BUT THE ONE WHOSE TRANSPORT IT IS,\n")
	g.pf("            // IS MALFORMED (docs/SPEC-TABLES.md §3.1, §3.3). The node\n")
	g.pf("            // table's is the ROOT body's alone, on the numbering's own\n")
	g.pf("            // rule — a second numbering cannot exist — and the BUILD\n")
	g.pf("            // VERSION's rides in the announcement and nowhere else. That\n")
	g.pf("            // is damage, and damage discards the whole load (§4).\n")
	g.pf("            r.report->damaged = true;\n")
	g.pf("            return false;\n        }\n")
	// Form 1 does not carry the writer's declaration order or presence rules.
	// The strict wire walk already rejects repeated field IDs; comparing this
	// reader's field order or defaults would reject lawful older writers.
	if len(st.Fields) > 0 {
		g.pf("        switch ( field_id )\n        {\n")
		for _, f := range st.Fields {
			id := tableFieldWireId(f)
			kind := tableScalarKind(f)
			wireKind := kind
			if f.Type.Pointer {
				// a pointer rides as a NODE INDEX under its own kind, so an
				// edit between a by-value nesting and a pointer reads as an
				// ordinary kind mismatch and is counted, never decoded as the
				// other shape (docs/SPEC-TABLES.md §3.1)
				kind, wireKind = tkNodeIndex, tkNodeIndex
			}
			if f.Array != ir.ArrayNone || (f.Type.Kind == ir.TBytes && !f.Type.Blob()) {
				wireKind = tkArray
			}
			if f.IsMap() {
				// A MAP RIDES AS AN ARRAY OF TABLES (docs/SPEC-TABLES.md §2.8):
				// kind 14 over element kind 13, so a reader that declares the
				// same name as a bounded array of a two-field table decodes it
				// as that array and neither spends a kind on the other.
				kind, wireKind = tkTable, tkArray
			}
			if f.KeyEnum != "" {
				// a KEYED body is its own kind, so the positional-to-keyed edit
				// (and its reverse) reads as a kind mismatch and is counted,
				// never decoded as the other body (docs/SPEC-TABLES.md §3.2)
				wireKind = tkKeyed
			}
			if f.Type.Kind == ir.TBytes && !f.Type.Blob() {
				kind = tkU8 // bytes travel as an array of u8 elements; a *bytes is a node index (§2.5)
			}
			g.pf("            case 0x%016xull: // %s\n            {\n", id, f.Name)
			g.pf("                if ( kind != %d )\n                {\n", wireKind)
			if plainScalar(f) {
				// THE WIDENING BRANCH (docs/SPEC-TABLES.md §4) lives inside
				// the mismatch branch, so a payload under the declared kind
				// never pays for it
				g.pf("                    if ( TableKindWidens( kind, %d ) )\n                    {\n", wireKind)
				g.pf("                        // WIDENED (§4): a kind that grew since the writer decodes\n")
				g.pf("                        // exactly at its own width, the value lands, one widened counts\n")
				g.emitWidenedScalarChecked(f, wireKind, "kind", "value."+f.Name, "                        ", "r", false, "r.report->damaged = true;", "return false;")
				if !st.IsMapEntry() || f.Name != ir.MapKeyFieldName {
					g.pf("                        r.report->widened++;\n")
				} // a generated entry key was counted once by the map key scan
				if f.Type.Optional {
					g.pf("                        value.%s_present = true;\n", f.Name)
				}
				if idx, ok := reqIdx[f]; ok {
					g.pf("                        req_seen_%d = true;\n", idx)
				}
				g.pf("                        break;\n                    }\n")
			}
			g.pf("                    // AT A POSITION THE READER DOES NAME, a field under\n")
			g.pf("                    // kind 32 takes this same rule and no other (§3)\n")
			g.pf("                    r.report->refused = true;\n")
			g.pf("                    r.report->refuse_reason = kind_mismatch;\n")
			g.pf("                    if ( !r.skip( kind ) )\n                    {\n                        r.report->damaged = true;\n                        return false;\n                    }\n")
			g.pf("                    break;\n                }\n")
			g.emitTableReadField(f, kind)
			if f.Type.Optional {
				// the field rode, so it is PRESENT — content decides nothing
				// here either (docs/SPEC-TABLES.md §2.3)
				g.pf("                value.%s_present = true;\n", f.Name)
			}
			if idx, ok := reqIdx[f]; ok {
				g.pf("                req_seen_%d = true; // | required: the id rode (§2.3)\n", idx)
			}
			g.pf("                break;\n            }\n")
		}
		if g.isVar(st.Name) {
			// THE RESERVED NODE-TABLE ID (docs/SPEC-TABLES.md §3.1). A reader
			// that HOLDS the numbering has already consumed the table before it
			// decodes any body, so the transport it rode in is stepped over
			// here and NEVER counted unknown: the reserved id is not a field of
			// the table, it is where the numbering travelled. An `unknown` here
			// would mean "a build without kind 17", which is the difference §4
			// exists to report and not one this reader has.
			g.pf("            case 0x%016xull:\n            {\n", ir.TableNodeWireId)
			g.pf("                if ( !r.skip( kind ) )\n                {\n                    r.report->damaged = true;\n                    return false;\n                }\n")
			g.pf("                break;\n            }\n")
		}
		g.pf("            default:\n            {\n")
		g.pf("                r.report->unknown++;\n")
		g.emitUnknownArm("                ")
		g.pf("                break;\n            }\n")
		g.pf("        }\n    }\n}\n\n")
	} else {
		g.pf("        r.report->unknown++;\n")
		g.emitUnknownArm("        ")
		g.pf("    }\n}\n\n")
	}

	// buffer-level convenience entry. A VARIABLE-LENGTH table has none: it is
	// never held by value, so its Load takes the caller's region and hands back
	// the root instead (docs/SPEC-TABLES.md §2).
	if g.retain || g.isVar(st.Name) || st.IsMapEntry() {
		return
	}
	g.pf("// THE FORM BYTE IS READ FIRST, before the trailer and before any body, so a\n")
	g.pf("// file that is both a newer form and damaged is a REFUSAL and never damage.\n")
	g.pf("// A refusal moves none of the report's five counters, because nothing was\n")
	g.pf("// decoded and there is nothing to count (docs/SPEC-TABLES.md §3).\n")
	g.pf("inline TableOpenVerdict %sLoadVerdict( %s & value, const uint8_t * buffer, int64_t bytes, TableReport * report )\n{\n", st.Name, st.Name)
	g.pf("    TableReport ignored;\n")
	g.pf("    TableReport * to = report != NULL ? report : &ignored;\n")
	g.pf("    TableIdTable table;\n")
	g.pf("    int64_t body_bytes = 0;\n")
	if st.Integrity != "" {
		// THE INTEGRITY TRAILER, BEFORE THE TABLE IS OPENED (docs/SPEC-TABLES.md
		// §2.14, §3.4 THE FRAMING): a missing or mismatched trailer is
		// whole-file DAMAGE named integrity_mismatch, with nothing decoded, as
		// the Go oracle's tableIntegrityOpen does (internal/codegen/gotable/
		// integrity.go). The read then proceeds over the file without it.
		g.pf("    if ( buffer != NULL && bytes > 0 && buffer[0] == kTableWireForm && !schema_integrity_holds( buffer, bytes ) )\n    {\n")
		g.pf("        %sReset( value );\n", st.Name)
		g.pf("        to->damaged = true;\n")
		g.pf("        to->damage_reason = integrity_mismatch;\n")
		g.pf("        return TableOpenDamaged;\n    }\n")
		g.pf("    if ( buffer != NULL && bytes > 0 && buffer[0] == kTableWireForm ) { bytes -= 4; } // checked form-1 trailer only\n")
	}
	g.pf("    const TableOpenVerdict verdict = TableOpen( buffer, bytes, table, body_bytes );\n")
	g.pf("    if ( verdict != TableOpenOk )\n    {\n")
	g.pf("        %sReset( value );\n", st.Name)
	g.pf("        if ( verdict == TableOpenDamaged )\n        {\n            to->damaged = true;\n            to->refuse_reason = wire_damaged;\n        }\n")
	g.pf("        else\n        {\n")
	g.pf("            // FORM 2 IS A STREAM FORM AND NEVER A FILE'S OWN FORM: a message\n")
	g.pf("            // stored on its own is not readable, because its table is\n")
	g.pf("            // somewhere else, and the refusal says so BY NAME rather than\n")
	g.pf("            // merely by form byte (docs/SPEC-TABLES.md §3.3).\n")
	g.pf("            to->refused = true;\n")
	g.pf("            to->refuse_reason = unknown_form; // a form byte this FILE read does not carry (§3, §6.5)\n")
	g.pf("            to->reason = bytes > 0 && buffer[0] == kTableWireMessageForm ? message_form_as_file : newer_form;\n")
	g.pf("        }\n")
	g.pf("        return verdict;\n    }\n")
	g.pf("    // ANY BYTE BETWEEN THE ROOT'S TERMINATOR AND THE TABLE'S FIRST ENTRY IS\n")
	g.pf("    // MALFORMED, because no field claims it and the two ends of the file\n")
	g.pf("    // have met: nothing is decoded and one event is counted (§3).\n")
	g.pf("    if ( TableBodyEndsEarly( buffer + 1, body_bytes, table ) )\n    {\n")
	g.pf("        %sReset( value );\n", st.Name)
	g.pf("        to->damaged = true;\n")
	g.pf("        to->refuse_reason = wire_damaged;\n")
	g.pf("        return TableOpenDamaged;\n    }\n")
	g.pf("    // THE STRICT FORM-1 WALK (docs/SPEC-TABLES.md §6.5): every condition\n")
	g.pf("    // decidable from the wire alone, before any value is decoded. A false\n")
	g.pf("    // answer is the strict read's refusal and nothing is decoded.\n")
	g.pf("    if ( !TableStrictWalk( buffer + 1, body_bytes, table, to ) )\n    {\n")
	g.pf("        %sReset( value );\n", st.Name)
	g.pf("        return TableOpenDamaged;\n    }\n")
	g.pf("    TableReader r( buffer + 1, body_bytes, to, &table );\n")
	g.pf("    r.nested = false; // the ROOT body, the one that may carry a node table\n")
	g.pf("    const int32_t non_finite_before = to->non_finite_floats;\n")
	g.pf("    const bool damaged_before = to->damaged;\n")
	g.pf("    to->damaged = false;\n")
	g.pf("    const bool whole = %sLoadBody( r, value );\n", st.Name)
	// A NON-FINITE FLOAT REFUSES THE READ, the strict one too, and outranks
	// any damage the walk met after it (docs/SPEC-TABLES.md §3.3): nothing lands.
	g.pf("    if ( TableNonFiniteRefused( to, non_finite_before ) )\n    {\n        to->damaged = to->damaged || damaged_before;\n        %[1]sReset( value );\n        return TableOpenRefused;\n    } // a NaN or an infinity: nothing lands (§3.3)\n", st.Name)
	// DAMAGE DISCARDS THE WHOLE LOAD (docs/SPEC-TABLES.md §4): nothing the
	// walk decoded is handed back, and the verdict is the damage.
	g.pf("    if ( to->damaged )\n    {\n        %[1]sReset( value );\n        return TableOpenDamaged;\n    } // damage discards the whole load (§4)\n", st.Name)
	g.pf("    to->damaged = damaged_before;\n")
	g.pf("    if ( !whole )\n    {\n        %[1]sReset( value );\n        return TableOpenBodyStopped;\n    }\n", st.Name)
	g.pf("    return TableOpenOk;\n}\n\n")
	g.pf("// The PLAIN %sLoad IS THE STRICT READ (docs/SPEC-TABLES.md §6.5): it\n", st.Name)
	g.pf("// refuses whatever the strict read refuses — malformed, out_of_range,\n")
	g.pf("// kind-mismatched, an unknown form or wire damage — with false as its\n")
	g.pf("// refusal value, the supplied report overwritten with this read's report\n")
	g.pf("// and its reason set, the value reset to its declared defaults. unknown and\n")
	g.pf("// widened alone never refuse.\n")
	g.pf("inline bool %sLoad( %s & value, const uint8_t * buffer, int64_t bytes, TableReport * report )\n{\n", st.Name, st.Name)
	g.pf("    TableReport ignored;\n")
	g.pf("    TableReport * out = report != NULL ? report : &ignored;\n")
	g.pf("    *out = TableReport(); // this read's report, not the caller's last one (§6.5)\n")
	g.pf("    const TableOpenVerdict verdict = %sLoadVerdict( value, buffer, bytes, out );\n", st.Name)
	g.pf("    if ( verdict != TableOpenOk || out->damaged || out->refused || out->missing_required )\n    {\n")
	g.pf("        // ONE TYPED REASON on the refusal path (docs/SPEC-TABLES.md §6.5, §11):\n")
	g.pf("        // the walk names the condition it met where it met it; a refusal it\n")
	g.pf("        // left unnamed is a form, damage, or a missing required field.\n")
	g.pf("        if ( out->refuse_reason == ok )\n        {\n")
	g.pf("            if ( verdict == TableOpenDamaged || out->damaged ) { out->refuse_reason = wire_damaged; }\n")
	g.pf("            else if ( out->refused ) { out->refuse_reason = unknown_form; }\n")
	g.pf("            else if ( out->missing_required ) { out->refuse_reason = missing_required; }\n")
	g.pf("            else\n            {\n                out->refuse_reason = wire_damaged;\n            }\n")
	g.pf("        }\n")
	g.pf("        %sReset( value );\n", st.Name)
	g.pf("        return false;\n    }\n")
	g.pf("    out->refuse_reason = ok;\n")
	g.pf("    return true;\n}\n\n")
}

// emitUnknownArm is the field this reader cannot name: skipped by its framing
// and counted, exactly as it always was. Under RETENTION the same skip runs
// inside the capture, which copies the field out with every reference
// resolved. It drops the field instead, counting one retain_lost, where an
// excluded class, a full buffer or damage the plain read never looked at says
// it cannot be kept (docs/SPEC-TABLES.md §6.6). Either way the read continues
// and the reader's own data is exactly what it would have been with retention
// off.
func (g *tableGen) emitUnknownArm(ind string) {
	if !g.retain {
		g.pf("%[1]sif ( !r.skip( kind ) )\n%[1]s{\n%[1]s    r.report->damaged = true;\n%[1]s    return false;\n%[1]s}\n", ind)
		return
	}
	// A RESERVED ID NEVER REACHES HERE, and it is excluded by construction
	// rather than by a branch: every body refuses the build version's id and
	// the message vocabulary's before this switch, refuses the node table's in
	// any body but the one whose transport it is, and consumes it in that one.
	// A fixed-class root, the one shape with no case of its own, gets no
	// retention at all.
	g.pf("%[1]sif ( !TableRetainCapture( retain, r, path, field_id, kind ) )\n%[1]s{\n%[1]s    r.report->damaged = true;\n%[1]s    return false;\n%[1]s}\n", ind)
}

// emitNodeIndexLoad reads one NODE INDEX and resolves it through the
// numbering, never following it (docs/SPEC-TABLES.md §3.1). `exact` is the ARM
// position's extra check: a reference-shaped arm's `L` must be the byte count
// of the reference it frames, and anything else is that arm's own framing
// damage (§3).
func (g *tableGen) emitNodeIndexLoad(f *ir.Field, dst, ind, rdr string, onBad []string, sfx string, exact bool) {
	g.emitNodeIndexLoadChecked(f, dst, ind, rdr, onBad, sfx, exact, false)
}

func (g *tableGen) emitNodeIndexLoadChecked(f *ir.Field, dst, ind, rdr string, onBad []string, sfx string, exact, forbidNull bool) {
	target := fmt.Sprintf("0x%016xull", ir.TableWireId(ir.PointeeWireName(f)))
	comment := "*" + f.Type.Name
	if f.Type.Blob() {
		target = blobTypeIdConst(f)
		comment = "*" + blobWord(f)
	}
	index := "node_index" + sfx
	g.pf("%s{\n%s    uint64_t %s = 0;\n", ind, ind, index)
	g.emitIfActions(ind+"    ", fmt.Sprintf("!%s.getleb( %s )", rdr, index), onBad...)
	if forbidNull {
		g.emitIfActions(ind+"    ", fmt.Sprintf("%s == 0", index), onBad...)
	}
	if g.elemNonDefaultVar != "" {
		g.pf("%s    if ( %s != 0 ) { %s = true; }\n", ind, index, g.elemNonDefaultVar)
	}
	if exact {
		g.emitIfActions(ind+"    ", fmt.Sprintf("%s.offset != %s.size", rdr, rdr), onBad...)
	}
	g.pf("%s    TableNodeResolve( nodes, %s, %s, %s, r.report ); // %s\n%s}\n", ind, dst, index, target, comment, ind)
}

// emitEnumRefLoad reads an enum's payload: the REFERENCE to its variant name's
// id, `0` for None (docs/SPEC-TABLES.md §3). A reference this reader's enum
// cannot name is §4's ordinary `unknown` — the field reads None and one event
// counts — and a reference ABOVE the entry count is framing damage.
func (g *tableGen) emitEnumRefLoad(f *ir.Field, dst, ind, rdr, onBad string) {
	g.emitEnumRefLoadChecked(f, dst, ind, rdr, onBad, false)
}

func (g *tableGen) emitEnumRefLoadChecked(f *ir.Field, dst, ind, rdr, onBad string, forbidDefault bool) {
	e := f.Type.Name
	defID := enumDefaultWireId(f)
	g.pf("%suint64_t variant_ref = 0;\n", ind)
	g.emitIfBlock(ind, fmt.Sprintf("if ( !%s.getleb( variant_ref ) )", rdr), onBad, "")
	if forbidDefault {
		if defID == 0 {
			g.emitIfBlock(ind, "if ( variant_ref == 0 )", onBad, "")
		} else {
			g.emitIfBlock(ind, fmt.Sprintf("if ( variant_ref != 0 && variant_ref <= (uint64_t) r.ids->count && r.ids->at( variant_ref ) == 0x%016xull )", defID), onBad, "")
		}
	}
	if g.elemNonDefaultVar != "" {
		if defID == 0 {
			g.pf("%sif ( variant_ref != 0 ) { %s = true; }\n", ind, g.elemNonDefaultVar)
		} else {
			g.pf("%sif ( variant_ref == 0 || ( variant_ref <= (uint64_t) r.ids->count && r.ids->at( variant_ref ) != 0x%016xull ) ) { %s = true; }\n", ind, defID, g.elemNonDefaultVar)
		}
	}
	if forbidDefault && defID == 0 {
		g.emitIfBlock(ind, "if ( variant_ref > (uint64_t) r.ids->count )", onBad, "")
	} else {
		g.pf("%sif ( variant_ref == 0 ) { %s = %s::None; } // the zero reference is the enum's None\n", ind, dst, e)
		g.emitIfBlock(ind, "else if ( variant_ref > (uint64_t) r.ids->count )", onBad, "")
	}
	g.pf("%selse if ( !TableEnumValue( r.ids->at( variant_ref ), %s ) )\n%s{\n", ind, dst, ind)
	g.pf("%s    %s = %s::None;\n%s    r.report->unknown++;%s\n%s}\n", ind, dst, e, ind, g.retainLostLine(ind+"    "), ind)
}

// retainLostInline is one EXCLUDED CLASS counted (docs/SPEC-TABLES.md §6.6),
// emitted into the RETAIN family only and beside the unknown the plain read
// already counts. The thing excluded is not a self-contained field, so putting
// it back is a splice into something the reader rebuilds rather than a field
// appended to a body. Every exclusion counts, so a caller that needs to know
// retention held reads one number.
// retainLostLine is the same count as a statement of its own: a newline and
// the indent, then the statement, so it never shares a line (clang-format
// writes one statement a line). It is empty when the unit retains nothing.
func (g *tableGen) retainLostLine(ind string) string {
	if !g.retain {
		return ""
	}
	return "\n" + ind + "r.report->retain_lost++;"
}

// retainLostLead is the statement on its own line ahead of the next one,
// which is written at ind; empty when the unit retains nothing.
func (g *tableGen) retainLostLead(ind string) string {
	if !g.retain {
		return ""
	}
	return "r.report->retain_lost++;\n" + ind
}

func (g *tableGen) emitTableReadField(f *ir.Field, kind int) {
	ind := "                "
	if g.retain && fieldDiscardsWhole(f) {
		// THE FIELD IS BEING READ AGAIN (docs/SPEC-TABLES.md §6.6): a repeated
		// table field and a union whose arm is written again, the same arm or
		// another, both replace everything the earlier occurrence held, so
		// every record under this field goes before the winning one is read.
		// A map, a list and a bounded array take this at the point their own
		// read commits to replace instead, and an enum-keyed array never takes
		// it at all.
		g.pf("%sTableRetainDiscardField( retain, path, %d );\n", ind, g.ordinal[f])
	}
	if f.IsMap() {
		g.emitMapReadField(f)
		return
	}
	if f.IsList() {
		g.emitListReadField(f)
		return
	}
	switch {
	case f.KeyEnum != "":
		// each triple is placed by its KEY REFERENCE, so a slot lands by name
		// however the enum moved; a key this reader cannot name is skipped by
		// its length and counted unknown, and a slot the writer never sent
		// keeps the prefill's default (docs/SPEC-TABLES.md §3.2)
		g.noteRef(f.KeyEnum)
		g.pf("%suint64_t body_len = 0;\n", ind)
		g.pf("%[1]sif ( !r.getleb( body_len ) || !r.room( body_len ) )\n%[1]s{\n%[1]s    r.report->damaged = true;\n%[1]s    return false;\n%[1]s}\n", ind)
		g.pf("%sint64_t body_end = r.offset + (int64_t) body_len;\n", ind)
		g.pf("%sif ( body_len >= 2 )\n%s{\n", ind, ind)
		g.pf("%s    uint8_t elem_kind = r.get8();\n", ind)
		g.pf("%s    uint64_t count = 0;\n", ind)
		g.pf("%[1]s    if ( !r.getleb( count ) )\n%[1]s    {\n%[1]s        r.report->damaged = true;\n%[1]s        r.offset = body_end;\n%[1]s        break;\n%[1]s    }\n", ind)
		g.pf("%s    // THE KEYED BODY'S ELEMENT KIND IS CLOSED, judged under any count\n", ind)
		g.pf("%s    // before the reader's declaration (§3, §4).\n", ind)
		g.pf("%[1]s    if ( !TableKeyedElementKind( elem_kind ) )\n%[1]s    {\n%[1]s        r.report->damaged = true;\n%[1]s        r.offset = body_end;\n%[1]s        break;\n%[1]s    }\n", ind)
		if widenableElement(f) {
			// THE WIDENING BRANCH at a keyed body's element kind (§4), inside
			// the mismatch branch and with a loop of its own, so the matching
			// loop below decodes at the declared width and nothing else
			g.pf("%s    if ( elem_kind != %d )\n%s    {\n", ind, ir.TableWireElemKind(f), ind)
			g.pf("%[1]s        if ( !TableKindWidens( elem_kind, %[2]d ) )\n%[1]s        {\n%[1]s            r.report->refused = true;\n%[1]s            r.report->refuse_reason = kind_mismatch;\n%[1]s            r.offset = body_end;\n%[1]s            break;\n%[1]s        }\n", ind, ir.TableWireElemKind(f))
			g.pf("%s        r.report->widened++; // ONE count for the field, every slot at the wire kind's width\n", ind)
			g.emitKeyedTriples(f, kind, ind+"    ", true)
			g.pf("%s    }\n%s    else\n%s    {\n", ind, ind, ind)
			g.emitKeyedTriples(f, kind, ind+"    ", false)
			g.pf("%s    }\n", ind)
		} else {
			g.pf("%[1]s    if ( elem_kind != %[2]d )\n%[1]s    {\n%[1]s        r.report->refused = true;\n%[1]s        r.report->refuse_reason = kind_mismatch;\n%[1]s        r.offset = body_end;\n%[1]s        break;\n%[1]s    }\n", ind, ir.TableWireElemKind(f))
			g.emitKeyedTriples(f, kind, ind, false)
		}
		g.pf("%s}\n", ind)
		g.pf("%sr.offset = body_end; // unread triples and slack skip via the length\n", ind)
	case f.Type.Blob(), f.Type.Pointer && f.Array == ir.ArrayNone:
		g.pf("%s// A POINTER FIELD'S PAYLOAD IS A NUMBER (docs/SPEC-TABLES.md §3.1): it is\n", ind)
		g.pf("%s// bounds-checked and resolved through the numbering, never FOLLOWED, so\n", ind)
		g.pf("%s// there is no traversal here and therefore no traversal bound.\n", ind)
		g.emitNodeIndexLoadChecked(f, "value."+f.Name, ind, "r", []string{"r.report->damaged = true;", "return false;"}, "", false, false)
	case f.Type.TextUnbounded():
		g.pf("%suint64_t len = 0;\n", ind)
		g.pf("%[1]sif ( !r.getleb( len ) || !r.room( len ) )\n%[1]s{\n%[1]s    r.report->damaged = true;\n%[1]s    return false;\n%[1]s}\n", ind)
		g.pf("%sif ( !TableUtf8Valid( r.buffer + r.offset, len ) )\n%s{\n", ind, ind)
		g.pf("%s    r.report->damaged = true;\n", ind)
		savedIndent := g.indent
		g.indent += ind
		g.emitTableResetField(f)
		g.indent = savedIndent
		g.pf("%s    r.offset += (int64_t) len;\n%s    break;\n%s}\n", ind, ind, ind)
		g.pf("%sif ( !schema_table_text_place_( nodes, value.%s, r.buffer + r.offset, (int64_t) len ) )\n%s{\n", ind, f.Name, ind)
		g.pf("%s    if ( !nodes.refused ) { r.report->damaged = true; }\n", ind)
		g.pf("%s    return false;\n%s}\n", ind, ind)
		g.pf("%sr.offset += (int64_t) len;\n", ind)
	case f.Type.Kind == ir.TString:
		g.pf("%suint64_t len = 0;\n", ind)
		g.pf("%[1]sif ( !r.getleb( len ) || !r.room( len ) )\n%[1]s{\n%[1]s    r.report->damaged = true;\n%[1]s    return false;\n%[1]s}\n", ind)
		g.pf("%s// ILL-FORMED TEXT IS DAMAGE (§3, §4): malformed counts, and damage\n%s// discards the whole load\n", ind, ind)
		g.pf("%sif ( !TableUtf8Valid( r.buffer + r.offset, len ) )\n%s{\n", ind, ind)
		g.pf("%s    r.report->damaged = true;\n", ind)
		savedIndent := g.indent
		g.indent += ind
		g.emitTableResetField(f)
		g.indent = savedIndent
		g.pf("%s    r.offset += (int64_t) len;\n%s    break;\n%s}\n", ind, ind, ind)
		g.pf("%suint64_t keep = len;\n", ind)
		g.pf("%[1]sif ( keep > %[2]d )\n%[1]s{\n%[1]s    keep = (uint64_t) TableUtf8Clamp( r.buffer + r.offset, len, %[3]d );\n%[1]s    r.report->refused = true;\n%[1]s    r.report->refuse_reason = out_of_range;\n%[1]s} // at a code point boundary (§3)\n", ind, f.Type.Size, f.Type.Size)
		g.pf("%smemcpy( value.%s, r.buffer + r.offset, (size_t) keep );\n", ind, f.Name)
		g.pf("%svalue.%s[keep] = 0;\n", ind, f.Name)
		g.pf("%svalue.%s_length = (int32_t) keep;\n", ind, f.Name)
		g.pf("%sr.offset += (int64_t) len;\n", ind)
	case f.Array != ir.ArrayNone || f.Type.Kind == ir.TBytes:
		bound := f.ArrayBound
		if f.Type.Kind == ir.TBytes {
			bound = f.Type.Size
		}
		counted := f.Type.Kind == ir.TBytes || f.Array == ir.ArrayCounted
		g.pf("%suint64_t body_len = 0;\n", ind)
		g.pf("%[1]sif ( !r.getleb( body_len ) || !r.room( body_len ) )\n%[1]s{\n%[1]s    r.report->damaged = true;\n%[1]s    return false;\n%[1]s}\n", ind)
		g.pf("%sint64_t body_end = r.offset + (int64_t) body_len;\n", ind)
		g.pf("%s// A BODY TOO SHORT FOR ITS OWN HEADER — the element kind byte and the\n", ind)
		g.pf("%s// count, so fewer than two bytes — is INERT (§4): the field keeps the\n", ind)
		g.pf("%s// value it has, no counter is raised, and the walk continues past L.\n", ind)
		g.pf("%sif ( body_len >= 2 )\n%s{\n", ind, ind)
		if f.Array == ir.ArrayCounted {
			g.pf("%s    const int32_t previous_count = value.%s_count;\n", ind, f.Name)
		}
		g.pf("%s    uint8_t elem_kind = r.get8();\n", ind)
		g.pf("%s    uint64_t count = 0;\n", ind)
		g.pf("%s    const bool counted_ok = r.getleb( count );\n", ind)
		g.pf("%s    // A DAMAGED COUNT stops the elements and nothing else: the field\n", ind)
		g.pf("%s    // RODE, so an optional is still PRESENT (§2.3) — only a foreign\n", ind)
		g.pf("%s    // ELEMENT KIND says the payload is not this array's at all.\n", ind)
		g.pf("%s    if ( !counted_ok ) { r.report->damaged = true; }\n", ind)
		if f.Array == ir.ArrayCounted && f.ArrayMin > 0 {
			// A COUNT BELOW THE DECLARED MIN IS REFUSED (docs/SPEC.md §5.1,
			// docs/SPEC-TABLES.md §4), before any element is placed — the
			// Go oracle's rule for the same count
			g.pf("%[1]s    // a count below the declared min A = %[2]d is refused (SPEC.md §5.1)\n%[1]s    if ( counted_ok && count < %[2]d )\n%[1]s    {\n%[1]s        r.report->refused = true;\n%[1]s        r.report->refuse_reason = out_of_range;\n%[1]s        r.offset = body_end;\n%[1]s        break;\n%[1]s    }\n", ind, f.ArrayMin)
		}
		g.pf("%s    // THE ELEMENT KIND IS CLOSED, judged under any count before the\n", ind)
		g.pf("%s    // reader's declaration (§3, §4).\n", ind)
		g.pf("%[1]s    if ( !TableArrayElementKind( elem_kind ) )\n%[1]s    {\n%[1]s        r.report->damaged = true;\n%[1]s        r.offset = body_end;\n%[1]s        break;\n%[1]s    }\n", ind)
		if widenableElement(f) {
			// THE WIDENING BRANCH at an element kind (docs/SPEC-TABLES.md
			// §4), inside the mismatch branch: ONE count for the field,
			// every element decoded at the wire kind's width
			g.pf("%s    else if ( elem_kind != %d )\n%s    {\n", ind, ir.TableWireElemKind(f), ind)
			g.pf("%[1]s        if ( !TableKindWidens( elem_kind, %[2]d ) )\n%[1]s        {\n%[1]s            r.report->refused = true;\n%[1]s            r.report->refuse_reason = kind_mismatch;\n%[1]s            r.offset = body_end;\n%[1]s            break;\n%[1]s        }\n", ind, ir.TableWireElemKind(f))
			g.emitRetainReplaced(f, ind+"        ")
			g.pf("%s        uint64_t widened_keep = count;\n", ind)
			g.pf("%[1]s        if ( widened_keep > %[2]d )\n%[1]s        {\n%[1]s            widened_keep = %[3]d;\n%[1]s            r.report->refused = true;\n%[1]s            r.report->refuse_reason = out_of_range;\n%[1]s        }\n", ind, bound, bound)
			g.emitCountBelowMin(f, "count", ind+"        ")
			g.pf("%s        TableReader widened_sub( r.buffer + r.offset, body_end - r.offset, r.report, r.ids );\n", ind)
			countLvalue := ""
			if f.Array == ir.ArrayCounted {
				countLvalue = fmt.Sprintf("value.%s_count", f.Name)
			}
			g.emitWidenedElements(f, ir.TableWireElemKind(f), "elem_kind", "value."+f.Name+"[%s]", countLvalue, "widened_keep", ind+"        ", "widened_sub")
			if f.Array == ir.ArrayCounted {
				g.emitCountedTailReset(f, ind+"        ")
			}
			g.pf("%s    }\n", ind)
		} else {
			g.pf("%[1]s    else if ( elem_kind != %[2]d )\n%[1]s    {\n%[1]s        r.report->refused = true;\n%[1]s        r.report->refuse_reason = kind_mismatch;\n%[1]s        r.offset = body_end;\n%[1]s        break;\n%[1]s    }\n", ind, ir.TableWireElemKind(f))
		}
		g.pf("%s    else\n%s    {\n", ind, ind)
		savedArrayElse := g.indent
		g.indent = savedArrayElse + "    "
		g.emitRetainReplaced(f, ind+"    ")
		g.pf("%s    uint64_t keep = count;\n", ind)
		g.pf("%[1]s    if ( keep > %[2]d )\n%[1]s    {\n%[1]s        keep = %[3]d;\n%[1]s        r.report->refused = true;\n%[1]s        r.report->refuse_reason = out_of_range;\n%[1]s    }\n", ind, bound, bound)
		g.emitCountBelowMin(f, "count", ind+"    ")
		g.pf("%s    // elements are BOUNDED by the field body: a count the length\n", ind)
		g.pf("%s    // cannot cover is damage, which discards the whole load (§4), and\n", ind)
		g.pf("%s    // the following fields' bytes are never fabricated into\n", ind)
		g.pf("%s    // elements\n", ind)
		g.pf("%s    TableReader sub( r.buffer + r.offset, body_end - r.offset, r.report, r.ids );\n", ind)
		if counted {
			g.pf("%s    uint64_t decoded = 0;\n", ind)
		}
		if f.IsTextList() && f.TextTotal > 0 {
			g.pf("%s    int64_t spent = 0;\n", ind)
		}
		g.pf("%s    for ( uint64_t i = 0; i < keep; i++ )\n%s    {\n", ind, ind)
		g.inStep("i", func() {
			g.emitTableReadElement(f, kind, ind+"        ")
		})
		if f.IsTextList() && f.TextTotal > 0 {
			elem := fmt.Sprintf("value.%s[(int32_t) i]", f.Name)
			if ir.TextListUnbounded(f) {
				if ir.TextListOptional(f) {
					g.pf("%s        if ( %s.value_present ) { spent += (int64_t) schema_table_text_placed_len_( nodes, %s.value ); }\n", ind, elem, elem)
				} else {
					g.pf("%s        spent += (int64_t) schema_table_text_placed_len_( nodes, %s.value );\n", ind, elem)
				}
			} else {
				if ir.TextListOptional(f) {
					g.pf("%s        if ( %s.value_present && %s.value_length > 0 ) { spent += (int64_t) %s.value_length; }\n", ind, elem, elem, elem)
				} else {
					g.pf("%s        if ( %s.value_length > 0 ) { spent += (int64_t) %s.value_length; }\n", ind, elem, elem)
				}
			}
			g.pf("%[1]s        if ( spent > %[2]d )\n%[1]s        {\n%[1]s            r.report->refused = true;\n%[1]s            r.report->refuse_reason = out_of_range;\n%[1]s            %[3]sReset( %[4]s );\n%[1]s            break;\n%[1]s        } // | total = %[5]d (§2.13)\n", ind, f.TextTotal, f.Type.Name, elem, f.TextTotal)
		}
		if counted {
			g.pf("%s        decoded = i + 1;\n", ind)
		}
		g.pf("%s    }\n", ind)
		if ir.TextListPlain(f) && ir.TextListUnbounded(f) {
			g.pf("%s    if ( nodes.refused ) { return false; }\n", ind)
		}
		if f.Type.Kind == ir.TBytes {
			g.pf("%s    value.%s_length = (int32_t) decoded;\n", ind, f.Name)
		} else if f.Array == ir.ArrayCounted {
			g.pf("%s    value.%s_count = (int32_t) decoded;\n", ind, f.Name)
			g.emitCountedTailReset(f, ind+"    ")
		}
		g.indent = savedArrayElse
		g.pf("%s    }\n", ind)
		g.pf("%s}\n", ind)
		g.pf("%sr.offset = body_end; // excess elements and slack skip via the length\n", ind)
	case kind == tkUnion:
		un := f.Type.Ref.(*ir.Union)
		g.pf("%suint64_t arm_ref = 0;\n", ind)
		g.pf("%[1]sif ( !r.getleb( arm_ref ) )\n%[1]s{\n%[1]s    r.report->damaged = true;\n%[1]s    return false;\n%[1]s}\n", ind)
		g.pf("%[1]sif ( arm_ref == 0 ) { value.%[2]s.type = %[3]sType::None; } // empty: the reference is the whole payload\n%[1]selse\n%[1]s{\n", ind, f.Name, un.Name)
		// the arm's whole read is the else branch's body: one level in
		in := ind + "    "
		g.pf("%[1]sif ( arm_ref > (uint64_t) r.ids->count )\n%[1]s{\n%[1]s    r.report->damaged = true;\n%[1]s    return false;\n%[1]s}\n", in)
		g.pf("%sconst uint64_t arm_id = r.ids->at( arm_ref );\n", in)
		g.pf("%[1]sif ( !r.has( 1 ) )\n%[1]s{\n%[1]s    r.report->damaged = true;\n%[1]s    return false;\n%[1]s}\n", in)
		g.pf("%sconst uint8_t arm_kind = r.get8();\n", in)
		g.pf("%suint64_t body_len = 0;\n", in)
		g.pf("%[1]sif ( !r.getleb( body_len ) || !r.room( body_len ) )\n%[1]s{\n%[1]s    r.report->damaged = true;\n%[1]s    return false;\n%[1]s}\n", in)
		g.pf("%s{\n%s    TableReader sub( r.buffer + r.offset, (int64_t) body_len, r.report, r.ids );\n", in, in)
		g.pf("%s    switch ( arm_id ) // the arm's NAME hash (docs/SPEC-TABLES.md §5)\n%s    {\n", in, in)
		wasField := g.unionField
		g.unionField = f
		defer func() { g.unionField = wasField }()
		for ai, v := range un.Variants {
			g.pf("%s        case 0x%016xull: // %s\n%s        {\n", in, ir.TableWireId(v.WireName()), v.Name, in)
			g.pf("%s            if ( arm_kind != %d )\n%s            {\n", in, armWireKind(v), in)
			g.emitArmWiden(v, "value."+f.Name, "arm_kind", "sub", fmt.Sprintf("value.%s.type", f.Name),
				un.Name+"Type::"+ir.GoExportName(v.Name), un.Name+"Type::None", in+"                ")
			g.pf("%s                // A RETYPED ARM IS JUDGED BY THE FIELD RULES (§3): the\n", in)
			g.pf("%s                // arm skips by L, the union reads None, and the parent reads on\n", in)
			g.pf("%s                value.%s.type = %sType::None;\n", in, f.Name, un.Name)
			g.pf("%s                r.report->refused = true;\n%s                r.report->refuse_reason = kind_mismatch;\n%s                break;\n%s            }\n", in, in, in, in)
			g.pf("%s            value.%s.type = %sType::%s;\n", in, f.Name, un.Name, ir.GoExportName(v.Name))
			g.inStep(strconv.Itoa(ai), func() {
				g.emitArmLoad(v, "value."+f.Name, in+"            ", "sub",
					fmt.Sprintf("value.%s.type", f.Name), un.Name+"Type::None", "")
			})
			g.pf("%s            break;\n%s        }\n", in, in)
		}
		g.pf("%s        default:\n", in)
		g.pf("%s            // an arm this reader cannot name: the value reads EMPTY and\n", in)
		g.pf("%s            // the body is skipped by its length, never misdecoded. The\n", in)
		g.pf("%s            // reset is explicit, not the prefill's: a repeated field id\n", in)
		g.pf("%s            // must not leave an arm decoded by an earlier occurrence\n", in)
		g.pf("%s            // standing (docs/SPEC-TABLES.md §4).\n", in)
		g.pf("%s            value.%s.type = %sType::None;\n", in, f.Name, un.Name)
		g.pf("%s            r.report->unknown++;%s\n%s            break;\n", in, g.retainLostLine(in+"            "), in)
		g.pf("%s    }\n%s}\n", in, in)
		g.pf("%sr.offset += (int64_t) body_len;\n", in)
		g.pf("%s}\n", ind)
	case kind == tkTable:
		g.pf("%suint64_t body_len = 0;\n", ind)
		g.pf("%[1]sif ( !r.getleb( body_len ) || !r.room( body_len ) )\n%[1]s{\n%[1]s    r.report->damaged = true;\n%[1]s    return false;\n%[1]s}\n", ind)
		g.pf("%s{\n%s    TableReader sub( r.buffer + r.offset, (int64_t) body_len, r.report, r.ids );\n", ind, ind)
		g.pf("%s    %s;\n", ind, g.loadCall(f, f.Type.Name, "sub", "value."+f.Name))
		g.emitLoadRefusal(f.Type.Name, ind+"    ")
		// A BODY'S TERMINATOR IS THE END OF ITS PAYLOAD (§3): a body whose
		// terminator is not the last byte of its `L` is framing damage, and
		// damage discards the whole load (§4).
		g.pf("%s    if ( sub.offset != sub.size )\n%s    {\n", ind, ind)
		g.pf("%s        r.report->damaged = true;\n", ind)
		g.pf("%s        %sReset( value.%s );\n", ind, f.Type.Name, f.Name)
		g.pf("%s    }\n%s}\n", ind, ind)
		g.pf("%sr.offset += (int64_t) body_len;\n", ind)
	case kind == tkEnum:
		g.emitEnumRefLoadChecked(f, "value."+f.Name, ind, "r", "r.report->damaged = true;\n                    return false;", false)
	default:
		g.emitTableReadScalarFromChecked(f, kind, "value."+f.Name, ind,
			"r", false, "r.report->damaged = true;", "return false;")
	}
}

// emitTableReadElement decodes one array element from the field-body
// sub-reader; truncation is damage, flags malformed, and the load that meets
// it is discarded whole (docs/SPEC-TABLES.md §4).
func (g *tableGen) emitTableReadElement(f *ir.Field, kind int, ind string) {
	g.emitTableReadElementInto(f, kind, fmt.Sprintf("value.%s[(int32_t) i]", f.Name), ind, "sub", "")
}

// emitTableReadElementInto is that decode into an explicit slot, which is what
// an ARRAY ARM needs: the elements live in the union overlay rather than in a
// field of the enclosing table (docs/SPEC-TABLES.md §2.6).
func (g *tableGen) emitTableReadElementInto(f *ir.Field, kind int, dst, ind, rdr, sfx string) {
	switch kind {
	case tkUnion:
		// AN ELEMENT OF AN ARRAY OF UNIONS IS AN ARM HEADER and carries its own
		// kind, so the arm rules apply once per element (§3). The element is
		// re-established as None before the arm is read, so a repeated field id
		// leaves no earlier arm standing (§4).
		un := f.Type.Ref.(*ir.Union)
		ref, id, length := "elem_arm_ref"+sfx, "elem_arm_id"+sfx, "elem_arm_len"+sfx
		armKind := "elem_arm_kind" + sfx
		wasPath, wasIndex := g.pathExpr, g.elemIndex
		g.pathExpr, g.elemIndex = g.step(f), "0"
		defer func() { g.pathExpr, g.elemIndex = wasPath, wasIndex }()
		g.pf("%s{\n%s    uint64_t %s = 0;\n", ind, ind, ref)
		g.pf("%[1]s    if ( !%[2]s.getleb( %[3]s ) )\n%[1]s    {\n%[1]s        r.report->damaged = true;\n%[1]s        break;\n%[1]s    }\n", ind, rdr, ref)
		g.pf("%s    %s.type = %sType::None;\n", ind, dst, un.Name)
		g.pf("%s    if ( %s != 0 ) // the zero reference is a None element in its place\n%s    {\n", ind, ref, ind)
		if g.elemNonDefaultVar != "" {
			g.pf("%s        %s = true;\n", ind, g.elemNonDefaultVar)
		}
		g.pf("%[1]s        if ( %[2]s > (uint64_t) r.ids->count )\n%[1]s        {\n%[1]s            r.report->damaged = true;\n%[1]s            break;\n%[1]s        }\n", ind, ref)
		g.pf("%s        const uint64_t %s = r.ids->at( %s );\n", ind, id, ref)
		g.pf("%[1]s        if ( !%[2]s.has( 1 ) )\n%[1]s        {\n%[1]s            r.report->damaged = true;\n%[1]s            break;\n%[1]s        }\n", ind, rdr)
		g.pf("%s        const uint8_t %s = %s.get8();\n", ind, armKind, rdr)
		g.pf("%s        uint64_t %s = 0;\n", ind, length)
		g.pf("%[1]s        if ( !%[2]s.getleb( %[3]s ) || !%[4]s.room( %[5]s ) )\n%[1]s        {\n%[1]s            r.report->damaged = true;\n%[1]s            break;\n%[1]s        }\n", ind, rdr, length, rdr, length)
		g.pf("%s        TableReader elem_arm%s( %s.buffer + %s.offset, (int64_t) %s, r.report, r.ids );\n", ind, sfx, rdr, rdr, length)
		g.pf("%s        switch ( %s ) // the arm's NAME hash (docs/SPEC-TABLES.md §5)\n%s        {\n", ind, id, ind)
		wasField := g.unionField
		g.unionField = f
		defer func() { g.unionField = wasField }()
		for ai, v := range un.Variants {
			g.pf("%s            case 0x%016xull: // %s\n%s            {\n", ind, ir.TableWireId(v.WireName()), v.Name, ind)
			g.pf("%s                if ( %s != %d )\n%s                {\n", ind, armKind, armWireKind(v), ind)
			g.emitArmWiden(v, dst, armKind, "elem_arm"+sfx, dst+".type",
				un.Name+"Type::"+ir.GoExportName(v.Name), un.Name+"Type::None", ind+"                    ")
			g.emitStatements(ind+"                    ", fmt.Sprintf("%s.type = %sType::None; r.report->refused = true; r.report->refuse_reason = kind_mismatch; break;", dst, un.Name))
			g.pf("%s                }\n", ind)
			g.pf("%s                %s.type = %sType::%s;\n", ind, dst, un.Name, ir.GoExportName(v.Name))
			g.inStep(strconv.Itoa(ai), func() {
				g.emitArmLoad(v, dst, ind+"                ", "elem_arm"+sfx, dst+".type", un.Name+"Type::None", sfx+"a")
			})
			g.pf("%s                break;\n%s            }\n", ind, ind)
		}
		g.pf("%[1]s            default:\n%[1]s                r.report->unknown++;\n%[1]s                %[2]sbreak; // an arm this reader cannot name: the element reads None, the body skips by its length\n", ind, g.retainLostLead(ind+"                "))
		g.pf("%s        }\n", ind)
		g.pf("%s        %s.offset += (int64_t) %s;\n", ind, rdr, length)
		g.pf("%s    }\n%s}\n", ind, ind)
	case tkNodeIndex:
		// one slot of an array of pointers: a node index, bounds-checked and
		// resolved through the numbering, never followed (§3.1)
		g.emitNodeIndexLoad(f, dst, ind, rdr, []string{"r.report->damaged = true;", "break;"}, sfx, false)
	case tkString:
		g.pf("%suint64_t elem_len%s = 0;\n", ind, sfx)
		g.pf("%[1]sif ( !%[2]s.getleb( elem_len%[3]s ) || !%[4]s.room( elem_len%[5]s ) )\n%[1]s{\n%[1]s    r.report->damaged = true;\n%[1]s    break;\n%[1]s}\n", ind, rdr, sfx, rdr, sfx)
		g.pf("%[1]sif ( !TableUtf8Valid( %[2]s.buffer + %[3]s.offset, elem_len%[4]s ) )\n%[1]s{\n%[1]s    r.report->damaged = true;\n%[1]s    %[5]sReset( %[6]s );\n%[1]s    %[7]s.offset += (int64_t) elem_len%[8]s;\n%[1]s    break;\n%[1]s}\n",
			ind, rdr, rdr, sfx, f.Type.Name, dst, rdr, sfx)
		if ir.TextListUnbounded(f) {
			g.pf("%[1]sif ( !schema_table_text_place_( nodes, ( %[2]s ).value, %[3]s.buffer + %[4]s.offset, (int64_t) elem_len%[5]s ) )\n%[1]s{\n%[1]s    if ( !nodes.refused ) { r.report->damaged = true; }\n%[1]s    break;\n%[1]s}\n",
				ind, dst, rdr, rdr, sfx)
		} else {
			m := ir.TextListValue(f).Type.Size
			g.pf("%suint64_t keep_elem%s = elem_len%s;\n", ind, sfx, sfx)
			g.pf("%[1]sif ( keep_elem%[2]s > %[3]d )\n%[1]s{\n%[1]s    keep_elem%[4]s = (uint64_t) TableUtf8Clamp( %[5]s.buffer + %[6]s.offset, elem_len%[7]s, %[8]d );\n%[1]s    r.report->refused = true;\n%[1]s    r.report->refuse_reason = out_of_range;\n%[1]s}\n",
				ind, sfx, m, sfx, rdr, rdr, sfx, m)
			g.pf("%smemcpy( ( %s ).value, %s.buffer + %s.offset, (size_t) keep_elem%s );\n", ind, dst, rdr, rdr, sfx)
			g.pf("%s( %s ).value[keep_elem%s] = 0;\n", ind, dst, sfx)
			g.pf("%s( %s ).value_length = (int32_t) keep_elem%s;\n", ind, dst, sfx)
		}
		g.pf("%s%s.offset += (int64_t) elem_len%s;\n", ind, rdr, sfx)
	case tkTable:
		g.pf("%suint64_t elem_len%s = 0;\n", ind, sfx)
		g.pf("%[1]sif ( !%[2]s.getleb( elem_len%[3]s ) || !%[4]s.room( elem_len%[5]s ) )\n%[1]s{\n%[1]s    r.report->damaged = true;\n%[1]s    break;\n%[1]s}\n", ind, rdr, sfx, rdr, sfx)
		g.pf("%s{\n%s    TableReader elem%s( %s.buffer + %s.offset, (int64_t) elem_len%s, r.report, r.ids );\n", ind, ind, sfx, rdr, rdr, sfx)
		g.pf("%s    %s;\n", ind, g.loadCall(f, f.Type.Name, "elem"+sfx, dst))
		g.emitLoadRefusal(f.Type.Name, ind+"    ")
		g.pf("%[1]s    if ( elem%[2]s.offset != elem%[3]s.size )\n%[1]s    {\n%[1]s        r.report->damaged = true;\n%[1]s        %[4]sReset( %[5]s );\n%[1]s    }\n", ind, sfx, sfx, f.Type.Name, dst)
		g.pf("%s}\n", ind)
		g.pf("%s%s.offset += (int64_t) elem_len%s;\n", ind, rdr, sfx)
	case tkEnum:
		g.pf("%s{\n", ind)
		g.emitEnumRefLoad(f, dst, ind+"    ", rdr, "r.report->damaged = true;\n                                break;")
		g.pf("%s}\n", ind)
	default:
		g.emitTableReadScalarFrom(f, kind, dst, ind,
			rdr, "r.report->damaged = true;", "break;")
		if g.elemNonDefaultVar != "" {
			g.pf("%sif ( %s ) { %s = true; }\n", ind, g.fieldDiffers(f, dst), g.elemNonDefaultVar)
		}
	}
}

// emitTableReadScalarFrom decodes one fixed-width scalar from the named
// reader into a storage lvalue, with range clamps where the schema declares
// them. onTrunc is the truncation action: a scalar FIELD stops the decode
// and an array ELEMENT breaks, both flagging damage, which discards the whole
// load (docs/SPEC-TABLES.md §4).
func (g *tableGen) emitTableReadScalarFrom(f *ir.Field, kind int, lvalue, ind, rdr string, onTrunc ...string) {
	g.emitTableReadScalarFromChecked(f, kind, lvalue, ind, rdr, false, onTrunc...)
}

func (g *tableGen) emitTableReadScalarFromChecked(f *ir.Field, kind int, lvalue, ind, rdr string, forbidDefault bool, onTrunc ...string) {
	width := tableKindWidth(kind)
	g.emitIfActions(ind, fmt.Sprintf("!%s.has( %d )", rdr, width), onTrunc...)
	switch kind {
	case tkBool:
		// A BOOL BYTE THAT IS NEITHER 0 NOR 1 reads true and is MALFORMED on
		// the strict read (docs/SPEC-TABLES.md §6.5), as the Go oracle
		// (internal/tablewire scalarAt) counts it.
		if forbidDefault {
			defByte := 0
			if f.HasDefault && f.DefBool {
				defByte = 1
			}
			g.pf("%[1]s{\n%[1]s    const uint8_t bool_byte = %[2]s.get8();\n%[1]s    if ( bool_byte > 1 )\n%[1]s    {\n%[1]s        r.report->damaged = true;\n%[1]s    }\n", ind, rdr)
			g.emitIfBlock(ind+"    ", fmt.Sprintf("else if ( bool_byte == %d )", defByte), strings.Join(onTrunc, " "), "")
			g.pf("%[1]s    %[2]s = bool_byte != 0;\n%[1]s}\n", ind, lvalue)
		} else {
			g.pf("%[1]s{\n%[1]s    const uint8_t bool_byte = %[2]s.get8();\n%[1]s    if ( bool_byte > 1 )\n%[1]s    {\n%[1]s        r.report->damaged = true;\n%[1]s    }\n%[1]s    %[3]s = bool_byte != 0;\n%[1]s}\n", ind, rdr, lvalue)
		}
	case tkF32:
		// A NaN OR AN INFINITY IS REFUSED ON ITS RAW BITS, before the bits
		// become a value and before the field is written (docs/SPEC-TABLES.md
		// §3.3): the read is refused as non_finite_float and the walk goes on,
		// so the framing verdict is the one a finite wire gets, and the load
		// that started it answers the refusal at its end and lands nothing. A
		// compressed float takes the test before its bounds.
		g.pf("%s{\n%s    const uint32_t decoded_bits = %s.get32();\n", ind, ind, rdr)
		g.pf("%s    if ( !TableBitsFinite32( decoded_bits ) ) { TableNonFiniteFloat( r.report ); }\n", ind)
		g.pf("%s    else\n%s    {\n", ind, ind)
		if f.HasFloatRange || forbidDefault {
			g.pf("%s        float decoded_f = table_bits_to_float( decoded_bits );\n", ind)
			if forbidDefault {
				g.emitIfActions(ind+"        ", g.fieldIsDefault(f, "decoded_f"), onTrunc...)
			}
			if f.HasFloatRange {
				g.pf("%[1]s        if ( decoded_f < %[2]s )\n%[1]s        {\n%[1]s            decoded_f = %[3]s;\n%[1]s            r.report->refused = true;\n%[1]s            r.report->refuse_reason = out_of_range;\n%[1]s        }\n", ind, formatFloat(f.FMin, true), formatFloat(f.FMin, true))
				g.pf("%[1]s        else if ( decoded_f > %[2]s )\n%[1]s        {\n%[1]s            decoded_f = %[3]s;\n%[1]s            r.report->refused = true;\n%[1]s            r.report->refuse_reason = out_of_range;\n%[1]s        }\n", ind, formatFloat(f.FMax, true), formatFloat(f.FMax, true))
				// A COMPRESSED FLOAT'S -0 IS +0 (docs/SPEC-TABLES.md §3.3; ruling
				// fixed-compressed-negzero): it lands as the value 0, uncounted,
				// as the fixed form's fixedNegZero lands it. Neither below nor
				// above zero is zero, and spells no float ==.
				g.pf("%[1]s        if ( !( decoded_f < 0.0f ) && !( decoded_f > 0.0f ) ) { decoded_f = 0.0f; } // -0 lands as +0\n", ind)
			}
			g.pf("%s        %s = decoded_f;\n", ind, lvalue)
		} else {
			g.pf("%s        %s = table_bits_to_float( decoded_bits );\n", ind, lvalue)
		}
		g.pf("%s    }\n%s}\n", ind, ind)
	case tkF64:
		g.pf("%s{\n%s    const uint64_t decoded_bits = %s.get64();\n", ind, ind, rdr)
		g.pf("%s    if ( !TableBitsFinite64( decoded_bits ) ) { TableNonFiniteFloat( r.report ); }\n", ind)
		if forbidDefault {
			g.pf("%s    else\n%s    {\n", ind, ind)
			g.pf("%s        const double decoded_d = table_bits_to_double( decoded_bits );\n", ind)
			g.emitIfActions(ind+"        ", g.fieldIsDefault(f, "decoded_d"), onTrunc...)
			g.pf("%s        %s = decoded_d;\n%s    }\n%s}\n", ind, lvalue, ind, ind)
		} else {
			g.pf("%[1]s    else\n%[1]s    {\n%[1]s        %[2]s = table_bits_to_double( decoded_bits );\n%[1]s    }\n%[1]s}\n", ind, lvalue)
		}
	default:
		// A TIMESTAMP IS THE INT64'S PAYLOAD under its own kind 36: the bytes
		// are two's complement and the storage is int64_t, so the decode takes
		// the signed spelling Go's emitter uses for the same count
		// (docs/SPEC-TABLES.md §2.11, §3; internal/codegen/gotable's read of
		// a timestamp field).
		signed := ir.TableKindSigned(kind) || (f.Type.Kind == ir.TInt && f.Type.Timestamp)
		storage := fmt.Sprintf("uint%d_t", width*8)
		if signed {
			storage = fmt.Sprintf("int%d_t", width*8)
		}
		if width == 16 {
			// the two lanes back into serialize's pair, low half first; the
			// signed conversion is bit-preserving
			storage = "serialize::uint128_t"
			if signed {
				storage = "serialize::int128_t"
			}
			g.pf("%[1]suint64_t lo_v = 0, hi_v = 0;\n%[1]s%[2]s.get128( lo_v, hi_v );\n", ind, rdr)
			g.pf("%s%s decoded_v = %s( ( serialize::uint128_t( hi_v ) << 64 ) | serialize::uint128_t( lo_v ) );\n", ind, storage, storage)
		} else {
			g.pf("%[1]s%[2]s decoded_v = %[3]s( %[4]s.%[5]s() );\n", ind, storage, storage, rdr, tableGet(width))
		}
		if forbidDefault {
			g.emitIfActions(ind, g.fieldIsDefault(f, "decoded_v"), onTrunc...)
		}
		// the declared range on the RAW scale — a fixed field's whole-unit
		// bounds shifted by F — clamps and counts as every bounded scalar
		// does (docs/SPEC-TABLES.md §4)
		if rlo, rhi, ok := ir.TableRawRange(f); ok {
			low, high := tableClampEnds(f, width)
			if low {
				lo := tableIntLit(rlo, signed, width)
				g.pf("%[1]sif ( decoded_v < %[2]s )\n%[1]s{\n%[1]s    decoded_v = %[3]s;\n%[1]s    r.report->refused = true;\n%[1]s    r.report->refuse_reason = out_of_range;\n%[1]s}\n", ind, lo, lo)
			}
			if high {
				hi := tableIntLit(rhi, signed, width)
				lead := "if"
				if low {
					lead = "else if"
				}
				g.pf("%[1]s%[2]s ( decoded_v > %[3]s )\n%[1]s{\n%[1]s    decoded_v = %[4]s;\n%[1]s    r.report->refused = true;\n%[1]s    r.report->refuse_reason = out_of_range;\n%[1]s}\n", ind, lead, hi, hi)
			}
		}
		if f.Type.Kind == ir.TBits && f.Type.Width < width*8 {
			maxv := (uint64(1) << f.Type.Width) - 1
			g.pf("%[1]sif ( decoded_v > %[2]dull )\n%[1]s{\n%[1]s    decoded_v = %[3]dull;\n%[1]s    r.report->refused = true;\n%[1]s    r.report->refuse_reason = out_of_range;\n%[1]s} // bits(%[4]d) width clamp\n", ind, maxv, maxv, f.Type.Width)
		}
		g.emitFlagsWidthClamp(f, "decoded_v", "r.report->", ind)
		g.pf("%s%s = decoded_v;\n", ind, lvalue)
	}
}

// ---- reflection descriptors ----

// tableFieldTypeName renders a field's schema-facing type name for the
// descriptor ("float32", "bits(9)", "Grade", "GunnerSettings").
func tableFieldTypeName(f *ir.Field) string { return ir.TableTypeSpelling(f) }

// unionArmLambda renders a descriptor lambda over a union's tag values: 0 is
// the empty arm, [1, N] the declared arms in tag order.
func unionArmLambda(un *ir.Union, result string, arm func(ir.UnionVariant) string, unknown, none string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "+[]( uint64_t v ) -> %s { switch ( v ) { case 0: return %s;", result, none)
	for i, v := range un.Variants {
		fmt.Fprintf(&b, " case %d: return %s;", i+1, arm(v))
	}
	fmt.Fprintf(&b, " default: return %s; } }", unknown)
	return b.String()
}

// resetLambda renders a type descriptor's reset column: the same in-place
// prefill the read path uses, behind a captureless lambda so the descriptor
// stays constant-initialisable. The storage a walk hands it is a live object
// of the type, so this assigns rather than starting a lifetime.
func resetLambda(name string) string {
	return fmt.Sprintf("+[]( void * p ) { %sReset( *(%s *) p ); }", name, name)
}

// unionArmsLambda renders a union field's arms column: a captureless lambda
// whose function-pointer conversion is a constant expression, so a descriptor
// that names it stays constant-initialised (docs/SPEC-TABLES.md §8). The arms table
// is a static inside it — no namespace-scope name to claim, and no first-use
// state on the surface a caller sees.
func (g *tableGen) unionArmsLambda(un *ir.Union, hoisted bool) string {
	var b strings.Builder
	b.WriteString("+[]() -> const TableUnionInfo * {")
	// AN ARM IS A FIELD LINE (docs/SPEC-TABLES.md §2.6): an arm that names no
	// declaration carries the FIELD row a field of its type would carry, its
	// offsets taken inside the union's storage. The rows are a static of this
	// lambda, so no namespace-scope name is claimed for them.
	general := false
	for _, v := range un.Variants {
		if !v.Body() && !v.Void() {
			general = true
		}
	}
	if general {
		saved := g.body.String()
		// AN ARM'S TAG LIST IS A DECLARATION, so it is emitted BEFORE the row
		// array and not inside its braced initializer. It is captured
		// separately for that reason alone.
		g.body.Reset()
		for _, v := range un.Variants {
			if v.Body() || v.Void() {
				continue
			}
			g.emitWideStatic(fieldSpelling{owner: un.Name}.wideName(v.F), v.F, "static const", "")
			g.emitTagsStatic(fieldSpelling{owner: un.Name}.tagsName(v.F), v.F.Tags, "static const", "")
		}
		tags := oneLine(g.body.String())
		// the rows are emitted through the ONE field-row emitter and captured,
		// so an arm's descriptor can never drift from a field's
		g.body.Reset()
		for _, v := range un.Variants {
			if v.Body() || v.Void() {
				continue
			}
			g.emitArmFieldInfo(un, v, hoisted)
		}
		rows := oneLine(g.body.String())
		g.body.Reset()
		g.body.WriteString(saved)
		if tags != "" {
			fmt.Fprintf(&b, " %s", tags)
		}
		// the array is named for its UNION: a NESTED-union arm's own rows are
		// emitted inside this initializer, where this name is already in scope,
		// so one name for both would shadow (-Wshadow is an error here)
		fmt.Fprintf(&b, " static const TableFieldInfo arm_fields_%s[] = { %s };", un.Name, rows)
	}
	b.WriteString(" static const TableUnionArmInfo arms[] = { { 0, NULL, NULL, 0 },")
	row := 0
	for _, v := range un.Variants {
		table, field := "NULL", "NULL"
		switch {
		case v.Void():
			// a PAYLOAD-FREE arm has neither: no record, no field row, no
			// storage (SPEC §4.8)
		case v.Body() && hoisted:
			table = "&" + v.Type + "TableInfo"
		case v.Body():
			table = v.Type + "TableType()"
		default:
			field = fmt.Sprintf("&arm_fields_%s[%d]", un.Name, row)
			row++
		}
		size, _ := ir.ArmLayout(g.unit, v)
		// THE ARM OFFSET IS FROM THE UNION'S OWN BASE, with the tag at zero:
		// a payload-free arm has no member to take an offset of, and its arm
		// row is the offset the other arms share (docs/SPEC-TABLES.md §8.1)
		offset := fmt.Sprintf("(uint32_t) offsetof( %s, %s )", un.Name, v.Name)
		if v.Void() {
			_, _, _, armOffset := ir.UnionLayout(g.unit, un)
			offset = fmt.Sprintf("%d", armOffset)
		}
		fmt.Fprintf(&b, " { %s, %s, %s, %d },", offset, table, field, size)
	}
	fmt.Fprintf(&b, " }; static const TableUnionInfo info = { (uint32_t) offsetof( %s, type ), (uint32_t) sizeof( %s::type ), arms }; return &info; }",
		un.Name, un.Name)
	return b.String()
}

// emitArmFieldInfo emits one general arm's TableFieldInfo row, spelled inside
// the union's storage (docs/SPEC-TABLES.md §2.6, §8.1).
func (g *tableGen) emitArmFieldInfo(un *ir.Union, v ir.UnionVariant, hoisted bool) {
	member := v.Name
	if armCompanioned(v) {
		member = v.Name + ".value"
	}
	g.emitFieldInfo(v.F, fieldSpelling{owner: un.Name, member: member, indent: "    ", guard: ""}, hoisted)
}

// oneLine folds an emitted block onto one line: the descriptor rows ride
// inside a lambda that is itself one line of a field's initializer.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// bigToDouble renders a big.Int as a C++ double literal for the descriptor's
// range fields (precision past 2^53 is documented as lost).
func bigToDouble(v *big.Int) string {
	f, _ := new(big.Float).SetInt(v).Float64()
	return formatFloat(f, false)
}

// emitTableDescriptor emits TableType<X>() — the reflection descriptor: a
// function-local static (one instance per process, ODR-safe in inline
// functions), built once on first use.
func (g *tableGen) emitTableDescriptor(st *ir.Struct) {
	guards := tableGuardStrings(st)
	// In a unit with pointers the descriptors are CONSTANT-INITIALISED data at
	// namespace scope, and a field's target is the ADDRESS of another
	// descriptor rather than a call. That is what makes a self- or
	// mutually-referential graph expressible at all: a lazy link cannot
	// describe Node -> *Node without re-entering its own initialisation, and
	// the read-modify-write it needed to try was a data race on first use. As
	// constant data the whole reflection surface is immutable and readable from
	// any thread at any time with no synchronisation.
	//
	// A pointer-free unit keeps the function-local statics it always had, to
	// the byte (docs/SPEC-TABLES.md §2.2, the zero-cost gate).
	hoisted := g.anyVariable
	indent := "    "
	if hoisted {
		indent = ""
	} else {
		g.pf("inline const TableTypeInfo * %sTableType()\n{\n", st.Name)
	}
	// THE SIDE TABLES TAKE THE LINKAGE OF THE THING THAT NAMES THEM. A
	// hoisted descriptor's rows and info are `inline` variables, so each is
	// one entity shared by every unit that includes this header, and the
	// linker keeps ONE unit's copy of each. A `static` tag list or wide range
	// beside them is a DIFFERENT entity in every unit, which is an ODR
	// violation the moment an inline variable's initializer names it
	// ([basic.def.odr]: corresponding names in the several definitions must
	// refer to the same entity) — and GCC makes it a link error rather than a
	// silent one, because it places such an array inside the COMDAT group of
	// the inline variable that references it, and the group the linker
	// discards takes the array with it while a non-group reference in the
	// same unit survives:
	//
	//   `tabledemo::WeaponConfig_tags' referenced in section `.data.rel.local'
	//   ... defined in discarded section `...[tabledemo::WeaponConfigTableInfo]'
	//
	// So the hoisted side tables are `inline` too: one entity, its own
	// COMDAT, and no group whose discarding can strand a reference. A
	// FUNCTION-LOCAL descriptor keeps `static` — a static local of an inline
	// function is already one entity per program, and `inline` is not a
	// storage class a block-scope declaration may carry.
	qualifier := "static const"
	if hoisted {
		qualifier = "inline const"
	}
	infoQualifier := "static const"
	switch {
	case len(st.Fields) > 0:
		// the WIDE kinds' exact raw ranges (docs/SPEC-TABLES.md §8.2), one
		// constant per bounded wide field, named from the descriptor row
		for _, f := range st.Fields {
			if !ir.TableKindWide(tableScalarKind(f)) {
				continue
			}
			rlo, rhi, ok := ir.TableRawRange(f)
			if !ok {
				continue
			}
			lo0, lo1 := wideLanes(rlo)
			hi0, hi1 := wideLanes(rhi)
			g.pf("%s%s TableWideRange %s_%s_wide = { { %sull, %sull }, { %sull, %sull } };\n",
				indent, qualifier, st.Name, f.Name, lo0, lo1, hi0, hi1)
		}
		// the TAG lists (docs/SPEC-TABLES.md §8.1), one constant per tagged
		// field and one for a tagged declaration, named from the descriptor
		// row as the wide ranges are
		for _, f := range st.Fields {
			g.emitTagsStatic(fieldSpelling{owner: st.Name}.tagsName(f), f.Tags, qualifier, indent)
		}
		g.emitTagsStatic(st.Name+"_tags", st.Tags, qualifier, indent)
		if hoisted {
			g.pf("inline const TableFieldInfo %sTableFields[] = {\n", st.Name)
		} else {
			g.pf("    %s TableFieldInfo fields[] = {\n", qualifier)
		}
		for _, f := range st.Fields {
			g.emitFieldInfo(f, fieldSpelling{owner: st.Name, member: f.Name, indent: indent, guard: guards[f.Name]}, hoisted)
		}
		if hoisted {
			g.pf("};\n")
			g.pf("inline const TableTypeInfo %sTableInfo = { \"%s\", (uint32_t) sizeof( %s ), %d, %sTableFields, %s%s, %s, %v };\n",
				st.Name, st.Name, st.Name, len(st.Fields), st.Name, resetLambda(st.Name), g.modeColumn(st), annotationColumns(st.Doc, st.Tags, st.Name+"_tags"), st.JsonArray)
		} else {
			g.pf("    };\n")
			g.pf("    %s TableTypeInfo info = { \"%s\", (uint32_t) sizeof( %s ), %d, fields, %s%s, %s, %v };\n",
				infoQualifier, st.Name, st.Name, len(st.Fields), resetLambda(st.Name), g.modeColumn(st), annotationColumns(st.Doc, st.Tags, st.Name+"_tags"), st.JsonArray)
		}
	case hoisted:
		g.emitTagsStatic(st.Name+"_tags", st.Tags, qualifier, indent)
		g.pf("inline const TableTypeInfo %sTableInfo = { \"%s\", (uint32_t) sizeof( %s ), 0, NULL, %s%s, %s, %v };\n",
			st.Name, st.Name, st.Name, resetLambda(st.Name), g.modeColumn(st), annotationColumns(st.Doc, st.Tags, st.Name+"_tags"), st.JsonArray)
	default:
		g.emitTagsStatic(st.Name+"_tags", st.Tags, qualifier, indent)
		g.pf("    %s TableTypeInfo info = { \"%s\", (uint32_t) sizeof( %s ), 0, NULL, %s%s, %s, %v };\n",
			infoQualifier, st.Name, st.Name, resetLambda(st.Name), g.modeColumn(st), annotationColumns(st.Doc, st.Tags, st.Name+"_tags"), st.JsonArray)
	}
	if hoisted {
		g.pf("inline const TableTypeInfo * %sTableType() { return &%sTableInfo; }\n\n", st.Name, st.Name)
		return
	}
	g.pf("    return &info;\n}\n\n")
}

// fieldSpelling is HOW one descriptor row names its storage: the type
// offsetof takes, the member path inside it, and the indentation and guard
// columns of the row. A table's field spells `Owner, field`; a UNION ARM
// spells `Union, arm` — or `Union, arm.value` where the arm carries a
// companion (docs/SPEC-TABLES.md §2.6) — so one emitter serves both and an
// arm's descriptor can never drift from a field's.
type fieldSpelling struct {
	owner  string // the type offsetof and sizeof name
	member string // the member path within it
	indent string
	guard  string
	// outside marks a field of a `type` NO TABLE CLOSURE REACHES
	// (docs/SPEC-TABLES.md §8.2). The two columns that describe the TABLE
	// WIRE are empty there — such a type has none, and its field ids were
	// never checked for collisions (§5's refusal is scoped to the closure, as
	// §16.4's key refusal is), so filling them would hand a tool two fields
	// under one id and a text-form key for a text form that does not exist.
	outside bool
}

// wideName is the name of the TableWideRange static a wide-kind row points at.
func (sp fieldSpelling) wideName(f *ir.Field) string { return sp.owner + "_" + f.Name + "_wide" }

// emitWideStatic emits one wide-kind exact raw range as a constant TableWideRange
// (docs/SPEC-TABLES.md §8.2), and nothing when the field has no wide raw range.
func (g *tableGen) emitWideStatic(name string, f *ir.Field, qualifier, indent string) {
	if !ir.TableKindWide(tableScalarKind(f)) {
		return
	}
	rlo, rhi, ok := ir.TableRawRange(f)
	if !ok {
		return
	}
	lo0, lo1 := wideLanes(rlo)
	hi0, hi1 := wideLanes(rhi)
	g.pf("%s%s TableWideRange %s = { { %sull, %sull }, { %sull, %sull } };\n",
		indent, qualifier, name, lo0, lo1, hi0, hi1)
}

// tagsName is the name of the tag-list static a tagged row points at.
func (sp fieldSpelling) tagsName(f *ir.Field) string { return sp.owner + "_" + f.Name + "_tags" }

// emitTagsStatic emits one tag list as a constant array of string literals
// (docs/SPEC-TABLES.md §8.1), and nothing at all for an item with no tags:
// absence is 0 and NULL in the row, never a per-row empty array.
func (g *tableGen) emitTagsStatic(name string, tags []string, qualifier, indent string) {
	if len(tags) == 0 {
		return
	}
	literals := make([]string, len(tags))
	for i, tag := range tags {
		literals[i] = cStringLit([]byte(tag))
	}
	g.pf("%s%s char * const %s[] = { %s };\n", indent, qualifier, name, strings.Join(literals, ", "))
}

// annotationColumns renders a row's doc, num_tags and tags columns: the
// shared empty doc and a NULL list where the item carries none.
func annotationColumns(doc string, tags []string, tagsName string) string {
	docColumn := "TableDocNone"
	if doc != "" {
		docColumn = cStringLit([]byte(doc))
	}
	list := "NULL"
	if len(tags) > 0 {
		list = tagsName
	}
	return fmt.Sprintf("%s, %d, %s", docColumn, len(tags), list)
}

// tableZeroId is the id function a descriptor outside a table closure carries:
// present, and answering 0 for every value (docs/SPEC-TABLES.md §8.2).
const tableZeroId = "+[]( uint64_t ) -> uint64_t { return 0; }"

// emitFieldInfo emits ONE TableFieldInfo row (docs/SPEC-TABLES.md §8.1). It is
// the whole descriptor vocabulary in one place: a field of a table and an arm
// of a union are the same row, differing only in how the storage is spelled.
func (g *tableGen) emitFieldInfo(f *ir.Field, sp fieldSpelling, hoisted bool) {
	id := tableFieldWireId(f)
	jsonKey := cStringLit([]byte(ir.TableFieldJsonKey(f)))
	if sp.outside {
		id, jsonKey = 0, "NULL"
	}
	kind := tableScalarKind(f)
	if f.Type.Kind == ir.TBytes && !f.Type.Blob() {
		kind = tkU8
	}
	isArray := f.Array != ir.ArrayNone || (f.Type.Kind == ir.TBytes && !f.Type.Blob())
	if f.Type.Pointer {
		kind = tkNodeIndex // the descriptor states the WIRE (§8.1, §3.1); a byte buffer's slot is a node index too (§2.5)
	}
	counted := f.Array == ir.ArrayCounted || f.Type.Kind == ir.TBytes || f.Type.Kind == ir.TString

	// the count column, spelled the way the storage spells its own
	// extent: a keyed array DERIVES it from the key enum, so nothing
	// outside the array names its size (docs/SPEC-TABLES.md §2.4, §8.1)
	bound := "0"
	switch {
	case f.KeyEnum != "":
		bound = fmt.Sprintf("(int32_t) %s::Max", f.KeyEnum)
	case f.Array != ir.ArrayNone:
		bound = strconv.FormatInt(f.ArrayBound, 10)
	case f.Type.Kind == ir.TBytes, f.Type.Kind == ir.TString:
		// WIDE TEXT's bound is in CODE UNITS, which is what N counts
		// (SPEC.md §4.12) and what the text form clamps against (§16.2)
		bound = strconv.FormatInt(f.Type.Size, 10)
	}

	// `T::field`, never `T{}.field`: a member id-expression in an
	// unevaluated operand names the type without an object, where the
	// braced form makes the compiler materialise a whole value of T to
	// take the size of one member of it. cl runs out of heap space
	// doing that for a multi-megabyte aggregate (C1060 on the block
	// corpus, whose RenderFrame is 7.9 MB across ten fields).
	elemSize := fmt.Sprintf("(uint32_t) sizeof( %s::%s )", sp.owner, sp.member)
	if isArray {
		elemSize = fmt.Sprintf("(uint32_t) sizeof( %s::%s[0] )", sp.owner, sp.member)
	}
	if f.KeyEnum != "" {
		// a keyed field's storage is the keyed type; its SLOTS are what
		// a walker steps through, and offset already names the first
		elemSize = fmt.Sprintf("(uint32_t) sizeof( %s )", g.keyedSlots(sp.owner+"::", f)+"[0]")
	}

	countOffset := "0xffffffffu"
	if counted {
		companion := sp.member + "_count"
		if f.Type.Kind == ir.TBytes || f.Type.Kind == ir.TString {
			companion = sp.member + "_length"
		}
		countOffset = fmt.Sprintf("(uint32_t) offsetof( %s, %s )", sp.owner, companion)
	}

	elemSizeOverride := ""
	if (f.Type.Pointer && f.Array == ir.ArrayNone) || f.Type.TextUnbounded() {
		// a pointer's storage IS the reference slot: offset names it,
		// elem_size is the slot's width, and there is no companion
		elemSizeOverride = "(uint32_t) sizeof( TableRef )"
		counted = false
		bound = "0"
	}
	if elemSizeOverride != "" {
		elemSize = elemSizeOverride
		countOffset = "0xffffffffu"
	}
	if f.IsMap() || f.IsList() {
		// AN OUT-OF-LINE ARRAY (docs/SPEC-TABLES.md §8.1): an array field whose
		// elements are not inline, and array_bound = 0 is what says so. kind is
		// the ELEMENT's, as on every array line: 13 for a map's entry, the
		// element's own for a list, 17 for a []*T. is_array and counted are
		// set, elem_size is the pitch, count_offset names the int32 count
		// beside the reference in the sixteen-byte slot, and offset names the
		// REFERENCE, which a walker resolves before it steps.
		isArray = true
		counted = true
		bound = "0"
		countOffset = fmt.Sprintf("(uint32_t) offsetof( %s, %s.count )", sp.owner, sp.member)
		if f.IsMap() {
			kind = tkTable
			elemSize = fmt.Sprintf("(uint32_t) sizeof( %s )", f.MapEntry.Name)
		} else {
			kind = listElementWireKind(f)
			elemSize = fmt.Sprintf("(uint32_t) sizeof( %s )", g.listElementType(f))
		}
	}
	table := "NULL"
	if f.IsMap() {
		// the generated ENTRY's descriptor: fields[0] is the key and fields[1]
		// the value (§2.8, §8.1)
		if hoisted {
			table = "&" + f.MapEntry.Name + "TableInfo"
		} else {
			table = fmt.Sprintf("%sTableType()", f.MapEntry.Name)
		}
	}
	if _, isStruct := f.Type.Ref.(*ir.Struct); f.Type.Kind == ir.TNamed && isStruct {

		if hoisted {
			// an ADDRESS, not a call: constant-initialisable, so a
			// self-reference (Node -> *Node) is simply &NodeTableInfo
			table = "&" + f.Type.Name + "TableInfo"
		} else {
			table = fmt.Sprintf("%sTableType()", f.Type.Name)
		}
		g.noteRef(f.Type.Name)
	}

	hasRange := "false"
	rangeMin, rangeMax := "0.0", "0.0"
	// THE EXACT INTEGER RANGE (docs/SPEC-TABLES.md §8.1, §4), the same columns
	// internal/codegen/gotable/exactrange_test.go TestGoExactIntegerRangeBounds
	// pins for Go: a signed integer kind fills the int64 pair, an unsigned kind
	// (and bits(N)) the uint64 pair, beside the float64 pair that stays for
	// float and fixed-point ranges.
	rangeIntMin, rangeIntMax := "0", "0"
	rangeUintMin, rangeUintMax := "0", "0"
	if f.Type.Kind == ir.TBits && !f.HasIntRange {
		// bits(N) declares its range by its WIDTH: [0, 2^N - 1]. The
		// codec has always out_of_range a read to it (docs/SPEC-TABLES.md §4);
		// carrying it here is what lets a generic walker apply the
		// same bound without re-deriving it from the type name.
		max := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(f.Type.Width)), big.NewInt(1))
		hasRange = "true"
		rangeMin, rangeMax = "0.0", bigToDouble(max)
		rangeUintMax = tableIntLit(max, false, 8)
	}
	// A ONE-SIDED declaration arrives here with BOTH sides filled from the
	// type's limit (docs/SPEC-TABLES.md §4.3, SPEC §4.6), exactly the rule
	// internal/check/onesided_test.go TestOneSidedIntegerRange pins for Go:
	// min alone -> max is the kind's maximum, max alone -> min is its minimum.
	// The clamp, the fixed form and the JSON read all take the same columns.
	if f.HasIntRange {
		hasRange = "true"
		rangeMin, rangeMax = bigToDouble(f.IntMin), bigToDouble(f.IntMax)
		if f.Type.Signed {
			rangeIntMin, rangeIntMax = tableIntLit(f.IntMin, true, 8), tableIntLit(f.IntMax, true, 8)
		} else {
			rangeUintMin, rangeUintMax = tableIntLit(f.IntMin, false, 8), tableIntLit(f.IntMax, false, 8)
		}
	} else if f.HasFloatRange {
		hasRange = "true"
		// THE RANGE IS HELD AT FLOAT32 (docs/SPEC-TABLES.md §3.3): a compressed
		// float's ends are float32(min) and float32(max), spelled exactly as
		// doubles, so a read that narrows its value first and a write that
		// casts the end back to float hold the one test every port holds, and
		// the 0.1f a writer saved under max = 0.1 reads back.
		rangeMin, rangeMax = formatFloat(float64(float32(f.FMin)), false), formatFloat(float64(float32(f.FMax)), false)
	}
	// THE WIDE KINDS (18-29) carry no int64/uint64 pair: their bounds may not
	// fit sixty-four bits and their exact raw range is the `wide` column
	// (docs/SPEC-TABLES.md §8.2). This is the Go oracle's rule, too.
	if ir.TableKindWide(tableScalarKind(f)) {
		rangeIntMin, rangeIntMax = "0", "0"
		rangeUintMin, rangeUintMax = "0", "0"
	}

	// the VOCABULARY columns: an enum's values, a union's arms and a
	// flags field's BITS are each a named set indexed by
	// [0, enum_max]. An enum's and a union's names carry the
	// table-wire id they ride under; a flags variant has none, and
	// that missing id is what tells the two apart at runtime
	// (docs/SPEC-TABLES.md §4, §5, §8).
	enumMax := "-1"
	enumName := "NULL"
	variantId := "NULL"
	arms := "NULL"
	enumDefault, enumDeprecated := "0", "NULL"
	switch ref := f.Type.Ref.(type) {
	case *ir.Enum:
		if f.Type.Kind == ir.TNamed {
			enumMax = fmt.Sprintf("%d", ref.Max)
			if lambda := enumDeprecatedLambda(ref); lambda != "" {
				g.storageAsserts = true
				enumDefault = fmt.Sprintf("%d", enumDefaultOrdinal(f, ref))
				enumDeprecated = lambda
			}
			enumName = fmt.Sprintf("+[]( uint64_t v ) { return EnumName( %s( v ) ); }", g.declRef(f.Type.Name, f.Type.DeclaredName()))
			variantId = fmt.Sprintf("+[]( uint64_t v ) -> uint64_t { uint64_t id = 0; TableEnumId( %s( v ), id ); return id; }", g.declRef(f.Type.Name, f.Type.DeclaredName()))
		}
	case *ir.Flags:
		if f.Type.Kind == ir.TNamed {
			// a flags mask is the wire's one POSITIONAL vocabulary
			// (docs/SPEC-TABLES.md §4): its variants are BIT POSITIONS, so
			// the descriptor names bits, and there is no variant id.
			enumMax = fmt.Sprintf("%d", len(ref.Variants)-1)
			enumName = fmt.Sprintf("+[]( uint64_t v ) { return FlagName%s( (int) v ); }", f.Type.Name)
		}
	case *ir.Union:
		// on an ARRAY of unions too (§2.6): the walker asks the same
		// column per element, at elem_size strides
		if f.Type.Kind == ir.TNamed {
			enumMax = fmt.Sprintf("%d", len(ref.Variants))
			enumName = unionArmLambda(ref, "const char *", func(v ir.UnionVariant) string {
				return fmt.Sprintf("\"%s\"", v.Name)
			}, "\"???\"", "\"None\"")
			variantId = unionArmLambda(ref, "uint64_t", func(v ir.UnionVariant) string {
				return fmt.Sprintf("0x%016xull", ir.TableWireId(v.WireName()))
			}, "0", "0")
			arms = g.unionArmsLambda(ref, hoisted)
			for _, v := range ref.Variants {
				g.noteRef(v.Type)
			}
		}
	}
	if sp.outside && variantId != "NULL" {
		// OUTSIDE A TABLE CLOSURE THE FUNCTION ANSWERS 0
		// (docs/SPEC-TABLES.md §8.2), the same answer the registry's
		// ViewVariant rows give: §5's refusals are scoped to the closure, so
		// nothing ever checked these ids. It stays a FUNCTION rather than
		// becoming NULL, because a null id function beside a non-null name
		// function is what identifies a flags field (§8.1).
		variantId = tableZeroId
	}

	presentOffset := "0xffffffffu"
	if f.Type.Optional {
		presentOffset = fmt.Sprintf("(uint32_t) offsetof( %s, %s_present )", sp.owner, sp.member)
	}

	// the KEY's vocabulary on an enum-keyed array (docs/SPEC-TABLES.md §8):
	// functions of the KEY, not of the storage index — a walker
	// stepping [0, array_bound) asks about index + 1 and prints slots
	// by name without the schema files
	keyTypeName, keyName, keyId := "NULL", "NULL", "NULL"
	if f.KeyEnum != "" {
		keyTypeName = cStringLit([]byte(f.KeyEnum))
		keyName = fmt.Sprintf("+[]( uint64_t v ) { return EnumName( %s( v ) ); }", g.enumRefName(f.KeyEnum))
		keyId = fmt.Sprintf("+[]( uint64_t v ) -> uint64_t { uint64_t id = 0; TableEnumId( %s( v ), id ); return id; }", g.enumRefName(f.KeyEnum))
		if sp.outside {
			keyId = tableZeroId // §8.2, exactly as variant_id above
		}
		g.noteRef(f.KeyEnum)
	}

	pointerColumn := ""
	if g.anyVariable {
		// the three columns a pointered unit's descriptors carry: the
		// flag, and the two thunks the ONE walk cannot spell for itself
		// (docs/SPEC-TABLES.md §16.7)
		resolve, emplace := "NULL", "NULL"
		if f.Type.Blob() {
			// a byte buffer's slot resolves to its blob's header; the
			// walk allocates one through the runtime's own Emplace,
			// which takes a length no descriptor thunk could carry
			resolve = "[]( const void * slot ) -> const void * { return (const void *) TableBlobAt( *(const TableRef *) slot ); }"
		} else if f.Type.Pointer {
			t := f.Type.Name
			resolve = fmt.Sprintf("[]( const void * slot ) -> const void * { return (const void *) %sAt( *(const TableRef *) slot ); }", t)
			emplace = fmt.Sprintf("[]( TableWorker & worker, void * slot ) -> void * { return (void *) %sEmplace( worker, *(TableRef *) slot ); }", t)
		}
		pointerColumn = fmt.Sprintf("%v, %s, %s, ", f.Type.Pointer, resolve, emplace)
	}
	// the wide columns: a fixed field's F, and the exact raw range
	// where the declaration bounds one (docs/SPEC-TABLES.md §8.2)
	fracBits := 0
	if f.Type.Kind == ir.TFixed {
		fracBits = f.Type.FracBits
	}
	wide := "NULL"
	if _, _, ok := ir.TableRawRange(f); ok && ir.TableKindWide(tableScalarKind(f)) {
		wide = "&" + sp.wideName(f)
	}
	// a CONTAINER WITH NO DECLARED BOUND (docs/SPEC-TABLES.md §8.1, §2.9) is
	// filled from the IR SHAPE, exactly as the Go oracle's emitter does
	// (internal/codegen/gotable/codecs.go: `if f.IsList() || f.IsMap()`).
	// The column is never inferred from array_bound here: zero is a plain
	// scalar's bound too, and the row must be the one tell a walker reads.
	unboundedContainer := f.IsMap() || f.IsList()
	textList := 0
	if f.IsTextList() {
		if ir.TextListOptional(f) {
			textList = 2
		} else {
			textList = 1
		}
	}
	floatRangeColumn := ""
	if g.anyFloat {
		floatRangeColumn = fmt.Sprintf("%s, %s, ", rangeMin, rangeMax)
	}
	g.pf("%s    { \"%s\", %s, \"%s\", 0x%016xull, %d, %v, %s%v, %v, %s, (uint32_t) offsetof( %s, %s ), %s, %s, %s, %s, %s, %s%s, %s, %s, %s, %d, %s, %s, %s, %s, %s, %s, %s, %s, %s\"%s\", %s, %v, %v, %d, %d, %v, %d, %s, %s },\n",
		sp.indent, f.Name, jsonKey, tableFieldTypeName(f), id, kind, isArray, pointerColumn, counted, f.Type.Optional, bound,
		sp.owner, sp.member, elemSize, countOffset, presentOffset, table,
		hasRange, floatRangeColumn, rangeIntMin, rangeIntMax, rangeUintMin, rangeUintMax, fracBits, wide, enumMax, enumName, variantId,
		keyTypeName, keyName, keyId, arms, g.placeColumn(f), sp.guard, annotationColumns(f.Doc, f.Tags, sp.tagsName(f)), unboundedContainer, f.Required, textList, f.TextTotal, f.Type.TextUnbounded(),
		arrayMinColumn(f), enumDefault, enumDeprecated)
}

// arrayMinColumn is a counted array's declared minimum A (docs/SPEC.md §5.1),
// 0 for every other field.
func arrayMinColumn(f *ir.Field) int64 {
	if f.Array == ir.ArrayCounted {
		return f.ArrayMin
	}
	return 0
}

// enumDeprecatedOrdinals is the ordinals of e's variants marked
// `| deprecated` (docs/SPEC-TABLES.md §2.15), in declaration order: variant i
// is ordinal i+1, 0 is None.
func enumDeprecatedOrdinals(e *ir.Enum) []int {
	var out []int
	for i := range e.Variants {
		if i < len(e.VariantTags) && slices.Contains(e.VariantTags[i], "deprecated") {
			out = append(out, i+1)
		}
	}
	return out
}

// enumNotDeprecated is the write-side condition that expr names no deprecated
// variant of e (spelled typ at the call site), joined with &&, or "" when e
// marks none.
func enumNotDeprecated(e *ir.Enum, typ, expr string) string {
	var conds []string
	for _, o := range enumDeprecatedOrdinals(e) {
		conds = append(conds, fmt.Sprintf("%s != %s::%s", expr, typ, e.Variants[o-1]))
	}
	return strings.Join(conds, " && ")
}

// emitDeprecatedVariantAssert is THE WRITE SIDE OF A DEPRECATED VARIANT
// (docs/SPEC-TABLES.md §2.15 WRITE): a writer never writes one. A write-side
// check, so C++, an assert leg, holds it as a debug-only schema_assert
// (docs/SPEC.md §5.1), the JSON writer's rule on the variable save and its
// measure; the fixed form's write check counts it (fixedform.go). Nothing is
// emitted for an enum that marks no variant deprecated.
func (g *tableGen) emitDeprecatedVariantAssert(f *ir.Field, expr, ind string) {
	e, ok := f.Type.Ref.(*ir.Enum)
	if !ok {
		return
	}
	if cond := enumNotDeprecated(e, f.Type.Name, expr); cond != "" {
		g.pf("%sschema_assert( %s ); // a deprecated variant is never written, debug only (SPEC-TABLES §2.15)\n", ind, cond)
	}
}

// enumDeprecatedLambda spells the descriptor's enum_deprecated column: a
// captureless lambda naming the ordinals marked `| deprecated`
// (docs/SPEC-TABLES.md §2.15), or "" when the enum carries none.
func enumDeprecatedLambda(e *ir.Enum) string {
	var tests []string
	for i := range e.Variants {
		if i < len(e.VariantTags) && slices.Contains(e.VariantTags[i], "deprecated") {
			tests = append(tests, fmt.Sprintf("v == %d", i+1))
		}
	}
	if len(tests) == 0 {
		return ""
	}
	return "+[]( uint64_t v ) -> bool { return " + strings.Join(tests, " || ") + "; }"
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

// ---- string, bytes and flags defaults (SPEC §4.2) ----
//
// A string(N) or bytes(N) field may declare the bytes a fresh value holds,
// and a flags field the mask. The storage initializer, Reset and the writer's
// elision compare all read the same bytes, so a field holding its default is
// elided exactly as a scalar at its default is, and an absent field reads as
// it (docs/SPEC-TABLES.md §4). A field with no default keeps the empty and
// zero forms it always had, emitted by the same lines as before.

// byteListLit renders bytes as a braced list of hex octets, the initializer
// a uint8_t array takes.
func byteListLit(b []byte) string {
	parts := make([]string, len(b))
	for i, c := range b {
		parts[i] = fmt.Sprintf("0x%02x", c)
	}
	return "{ " + strings.Join(parts, ", ") + " }"
}

// flagsDefaultExpr renders a flags default as the declaration's own masks
// ored together, `( Perks_Shielded | Perks_Turbo )`, and `0` for the empty
// set.
func flagsDefaultExpr(f *ir.Field) string {
	fl, ok := f.Type.Ref.(*ir.Flags)
	if !ok || !f.HasDefault || f.DefInt == nil || f.DefInt.Sign() == 0 {
		return "0"
	}
	var names []string
	for i, v := range fl.Variants {
		if f.DefInt.Bit(i) == 1 {
			names = append(names, fl.Name+"_"+v)
		}
	}
	return "( " + strings.Join(names, " | ") + " )"
}

// lengthRidesTest is the condition under which whether a string or bytes
// field RIDES: with no default, a non-empty value; with one, a value that is
// not the default, length and bytes both.
// hasByteDefault reports a string or bytes default with at least one byte: an
// empty default is the zero form, and the zero form's lines already say it.
func hasByteDefault(f *ir.Field) bool {
	return f.HasDefault && len(f.DefBytes) > 0
}

func (g *tableGen) lengthRidesTest(f *ir.Field) string {
	if !hasByteDefault(f) {
		return fmt.Sprintf("value.%s_length > 0", f.Name)
	}
	lit := cStringLit(f.DefBytes)
	if f.Type.Kind == ir.TBytes {
		lit = fmt.Sprintf("%s_default", f.Name)
	}
	return fmt.Sprintf("!( value.%s_length == %d && memcmp( value.%s, %s, %d ) == 0 )", f.Name, len(f.DefBytes), f.Name, lit, len(f.DefBytes))
}

// emitBytesDefaultLocal declares the local a bytes default is compared
// against, ahead of the test that reads it. A string compares against its
// literal directly.
func (g *tableGen) emitBytesDefaultLocal(f *ir.Field) {
	if hasByteDefault(f) && f.Type.Kind == ir.TBytes {
		g.pf("    static const uint8_t %s_default[%d] = %s;\n", f.Name, len(f.DefBytes), byteListLit(f.DefBytes))
	}
}

// A replacement can shorten a counted array, including by damage. Every
// slot above the decoded prefix must have its declared default (#725).
func (g *tableGen) emitCountedTailReset(f *ir.Field, ind string) {
	typ, _ := g.cppFieldType(f.Type)
	if f.Type.Pointer {
		typ = "TableRef"
	}
	g.pf("%sfor ( int32_t tail = value.%s_count; tail < previous_count; tail++ )\n%s{\n", ind, f.Name, ind)
	saved := g.indent
	g.indent += ind
	g.emitTableResetOne("value."+f.Name+"[tail]", typ, f)
	g.indent = saved
	g.pf("%s}\n", ind)
}

// unitHasRequired reports whether any table of the unit marks a field
// `| required` (docs/SPEC-TABLES.md §2.3): only then does a body end ask the
// shared report whether a body below it was refused for a missing one. The
// oracle is internal/codegen/gotable/read.go unitHasRequired.
func (g *tableGen) unitHasRequired() bool {
	for _, st := range g.unit.Tables {
		for _, f := range st.Fields {
			if f.Required {
				return true
			}
		}
	}
	return false
}

// bornCount is a counted array's count at birth and at reset: A, the declared
// minimum of a [A..B]T count (docs/SPEC.md §4.2), since zero is outside that
// count's own range. A [..B]T count is born at 0.
func bornCount(f *ir.Field) string {
	if f.BornCount() > 0 {
		return fmt.Sprintf("%d; // born at its declared minimum (docs/SPEC.md §4.2)", f.BornCount())
	}
	return "0;"
}

// emitCountBelowMin is the read side of row 3's lower half (docs/SPEC.md
// §5.1): a counted array's count below its declared Min is refused, on every
// read the count arrives through.
func (g *tableGen) emitCountBelowMin(f *ir.Field, count, ind string) {
	if f.Array != ir.ArrayCounted || f.ArrayMin <= 0 {
		return
	}
	g.pf("%sif ( %s < %d ) // a count below the declared Min (§5.1 row 3)\n%s{\n", ind, count, f.ArrayMin, ind)
	g.pf("%s    r.report->refused = true;\n%s    r.report->refuse_reason = out_of_range;\n%s}\n", ind, ind, ind)
}

// countedBirthRides is the elision test of a [A..B]T field with A above zero,
// which is BORN AT A (docs/SPEC.md §4.2): it rides unless its count is A and
// each of those A elements is the element's default, the value a fresh one
// carries (internal/tablewire encodeArray's allBirth, gotable's
// emitCountedBirthRides). It emits the test into a local and answers that
// local's name, or "" for a field it does not apply to, whose test stays a
// count above zero. message picks the message form's measure for a table
// element; onBad is the statement a refused element measure runs.
func (g *tableGen) countedBirthRides(f *ir.Field, ind, onBad string, message bool, pass messagePass) string {
	born := f.BornCount()
	if f.Array != ir.ArrayCounted || born <= 0 || f.Required || f.Type.Optional {
		return ""
	}
	rides := "birth_rides_" + f.Name
	el := "value." + f.Name + "[bi]"
	was := g.elemIndex
	g.elemIndex = "bi"
	defer func() { g.elemIndex = was }()
	g.pf("%sbool %s = value.%s_count != %d; // born at %d: the birth value elides (§4.2)\n", ind, rides, f.Name, born, born)
	g.pf("%sfor ( int32_t bi = 0; !%s && bi < %d; bi++ )\n%s{\n", ind, rides, born, ind)
	in := ind + "    "
	switch {
	case f.Type.Pointer:
		g.pf("%sif ( %s.value != 0 ) { %s = true; } // null is a pointer slot's only default (§2.1)\n", in, el, rides)
	case f.IsTextList():
		switch {
		case ir.TextListOptional(f):
			g.pf("%sif ( %s.value_present ) { %s = true; }\n", in, el, rides)
		case ir.TextListUnbounded(f):
			g.pf("%sif ( %s.value.value != 0 ) { %s = true; }\n", in, el, rides)
		default:
			g.pf("%sif ( %s.value_length != 0 ) { %s = true; }\n", in, el, rides)
		}
	case tableScalarKind(f) == tkTable && message:
		g.pf("%sconst int64_t birth_bits = %s;\n", in, g.msgMeasureCall(f.Type.Name, g.msgAt(pass), el))
		g.pf("%sif ( birth_bits < 0 ) { return %s; }\n", in, messageBad(pass))
		g.pf("%sif ( birth_bits > %s ) { %s = true; }\n", in, msgRefBits, rides)
	case tableScalarKind(f) == tkTable:
		g.pf("%sconst int32_t birth_mark = ids.count;\n", in)
		g.pf("%sconst int64_t birth_bytes = %s;\n", in, g.measureCall(f, f.Type.Name, el))
		g.emitIfBlock(in, "if ( birth_bytes < 0 )", onBad, "")
		g.pf("%sids.truncate( birth_mark );\n", in)
		g.pf("%sif ( birth_bytes > 1 ) { %s = true; }\n", in, rides)
	case tableScalarKind(f) == tkUnion:
		g.pf("%sif ( %s.type != %sType::None ) { %s = true; }\n", in, el, f.Type.Name, rides)
	default:
		g.pf("%sif ( %s ) { %s = true; }\n", in, g.fieldDiffers(f, el), rides)
	}
	g.pf("%s}\n", ind)
	return rides
}

// countedRidesTest is a counted array's elision test on the file form: a
// count above zero, or the birth test of a [A..B]T field born at A.
func (g *tableGen) countedRidesTest(f *ir.Field, ind, onBad string) string {
	if rides := g.countedBirthRides(f, ind, onBad, false, messagePassSave); rides != "" {
		return rides
	}
	return fmt.Sprintf("value.%s_count > 0", f.Name)
}

// countMinAssert is row 3's lower half of the write contract (docs/SPEC.md
// §5.1): a counted array's count below its declared Min. C++ is an assert
// leg, so it is a debug-only schema_assert, as the storage bound beside it is.
func (g *tableGen) countMinAssert(ind string, f *ir.Field) {
	if f.Array != ir.ArrayCounted || f.ArrayMin <= 0 {
		return
	}
	g.storageAsserts = true
	g.pf("%sschema_assert( value.%s_count >= %d ); // a count below the declared Min, debug only (§5.1 row 3)\n", ind, f.Name, f.ArrayMin)
}
