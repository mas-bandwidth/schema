package gdscript

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// FieldCodec is how one field kind is stored, born, read and written. A card
// registers one per construct key it carries ([FieldKey], [ArrayKey]); the
// foundation registers bool, int, bits, float32 and float64 below. An array
// codec reaches its element through [Module.Element].
//
//   - Type is the GDScript static type of the member ("" for untyped).
//   - Default is the expression a fresh value holds (SPEC §5): the declared
//     default where there is one, the zero form otherwise.
//   - Zero is the ZERO value (never the declared default) the read gives the
//     untaken side of an if/else (docs/PACKET-WIRE-ALGORITHM.md §3.1): 0,
//     0.0, false, empty bytes, a zero count, None, a nested value zeroed.
//   - Read emits statements reading the field into target (a member path);
//     it must write target only after the read succeeded, and `return false`
//     on a refusal. The reader is `r`, the function's scratch local `t`.
//   - Write emits statements writing val, `return false` on a refusal. The
//     writer is `w`.
type FieldCodec struct {
	Type    func(m *Module, f *ir.Field) string
	Default func(m *Module, f *ir.Field) string
	Zero    func(m *Module, f *ir.Field) string
	Read    func(m *Module, f *ir.Field, target, ind string)
	Write   func(m *Module, f *ir.Field, val, ind string)
}

// codecFor is the codec of the field as declared: its array framing's when it
// has one, else its kind's. Generate has refused every key whose slot has not
// landed, so the carrier answers here.
func codecFor(f *ir.Field) FieldCodec {
	key := ArrayKey(f)
	if key == "" {
		key = FieldKey(f)
	}
	c, err := carrierFor(key)
	if err != nil {
		panic(err)
	}
	codec, ok := c.Codecs[key]
	if !ok {
		panic(fmt.Sprintf("gdscript: the carrier of %s registered no codec for it", key))
	}
	return codec
}

// Element is a field with its array framing removed: what an array codec
// hands back to [Module.TypeOf], [Module.DefaultOf], [Module.ReadField] and
// [Module.WriteField] for one element.
func (m *Module) Element(f *ir.Field) *ir.Field {
	e := *f
	e.Array = ir.ArrayNone
	e.ArrayBound = 0
	e.ArrayMin = 0
	return &e
}

// TypeOf, DefaultOf, ReadField and WriteField dispatch to the field's codec.
func (m *Module) TypeOf(f *ir.Field) string {
	if c := codecFor(f); c.Type != nil {
		return c.Type(m, f)
	}
	return ""
}

func (m *Module) DefaultOf(f *ir.Field) string { return codecFor(f).Default(m, f) }

func (m *Module) ZeroOf(f *ir.Field) string { return codecFor(f).Zero(m, f) }

func (m *Module) ReadField(f *ir.Field, target, ind string) { codecFor(f).Read(m, f, target, ind) }

func (m *Module) WriteField(f *ir.Field, val, ind string) { codecFor(f).Write(m, f, val, ind) }

// ---- the type: a class, its constructor, its read and write ----

// emitType writes a `type` as an inner class with every field present at its
// default (the storage principle, SPEC §6.1), New<T>, Write<T>, Read<T> (the
// top-level read, which ends the packet), _read_<T> (the body a nested read
// calls), and the Encode<T>/Decode<T> conveniences.
func (m *Module) emitType(st *ir.Struct) {
	cls := ClassName(st.Name)
	m.Printf("\n\nclass %s extends RefCounted:\n", cls)
	if len(st.Fields) == 0 {
		m.Printf("\tpass\n")
	}
	for _, f := range st.Fields {
		typ := m.TypeOf(f)
		if typ != "" {
			typ = ": " + typ
		}
		m.Printf("\tvar %s%s = %s\n", MemberName(f.Name), typ, m.DefaultOf(f))
	}

	m.Printf("\n\nstatic func New%s() -> %s:\n\treturn %s.new()\n", st.Name, cls, cls)

	m.Printf("\n\n# Write%s writes v in declared order; false on a refused value.\n", st.Name)
	m.Printf("static func Write%s(w: _SchemaWriter, v: %s) -> bool:\n", st.Name, cls)
	m.Printf("\tif v == null:\n\t\treturn w.misuse(\"%s is null\")\n", st.Name)
	m.emitWriteItems(st.Items, "\t")
	m.Printf("\treturn true\n")

	m.Printf("\n\n# _read_%s reads v's fields; false on a refusal (the reader says why).\n", st.Name)
	m.Printf("static func _read_%s(r: _SchemaReader, v: %s) -> bool:\n", st.Name, cls)
	m.Printf("\tvar t: Variant = null\n")
	m.emitReadItems(st.Items, "\t")
	m.Printf("\treturn true\n")

	m.Printf("\n\n# Read%s reads a whole packet: the fields, then its end (SPEC §5).\n", st.Name)
	m.Printf("static func Read%s(r: _SchemaReader, v: %s) -> bool:\n", st.Name, cls)
	m.Printf("\treturn _read_%s(r, v) and r.read_end()\n", st.Name)

	m.Printf("\n\nstatic func Encode%s(v: %s) -> PackedByteArray:\n", st.Name, cls)
	m.Printf("\tvar w := _SchemaWriter.new()\n\tif not Write%s(w, v):\n\t\treturn PackedByteArray()\n\treturn w.finish()\n", st.Name)

	m.Printf("\n\n# Decode%s answers the value, or null when the packet is refused.\n", st.Name)
	m.Printf("static func Decode%s(bytes: PackedByteArray) -> %s:\n", st.Name, cls)
	m.Printf("\tvar v := %s.new()\n\tif not Read%s(_SchemaReader.new(bytes), v):\n\t\treturn null\n\treturn v\n", cls, st.Name)
}

func (m *Module) emitWriteItems(items []ir.Item, ind string) {
	for _, item := range items {
		switch item := item.(type) {
		case *ir.FieldItem:
			m.WriteField(item.F, "v."+MemberName(item.F.Name), ind)
		case *ir.ConstItem:
			m.Printf("%sif not w.write_bits(%s, %d): # const\n%s\treturn false\n", ind, IntLit(item.Value), item.Bits, ind)
		case *ir.ReservedItem:
			m.emitWriteZeros(item.Bits, ind)
		case *ir.AlignItem:
			m.Printf("%sw.write_align()\n", ind)
		case *ir.Branch:
			m.Printf("%sif %s:\n", ind, branchCond(item))
			m.emitWriteItemsOrPass(item.Then, ind+"\t")
			if item.Else != nil {
				m.Printf("%selse:\n", ind)
				m.emitWriteItemsOrPass(item.Else, ind+"\t")
			}
		}
	}
}

func (m *Module) emitWriteItemsOrPass(items []ir.Item, ind string) {
	if len(items) == 0 {
		m.Printf("%spass\n", ind)
		return
	}
	m.emitWriteItems(items, ind)
}

// emitWriteZeros writes a reserved group: zero bits, 64 at a time.
func (m *Module) emitWriteZeros(bits int64, ind string) {
	for bits > 0 {
		n := min(bits, 64)
		m.Printf("%sif not w.write_bits(0, %d): # reserved\n%s\treturn false\n", ind, n, ind)
		bits -= n
	}
}

func (m *Module) emitReadItems(items []ir.Item, ind string) {
	for _, item := range items {
		switch item := item.(type) {
		case *ir.FieldItem:
			m.ReadField(item.F, "v."+MemberName(item.F.Name), ind)
		case *ir.ConstItem:
			// a const group must read back its value (SPEC §4.3)
			m.Printf("%st = r.read_bits(%d)\n%sif r.failed:\n%s\treturn false\n", ind, item.Bits, ind, ind)
			m.Printf("%sif t != %s:\n%s\tr.refuse(r.VALUE_OUT_OF_RANGE)\n%s\treturn false\n", ind, IntLit(item.Value), ind, ind)
		case *ir.ReservedItem:
			bits := item.Bits
			for bits > 0 {
				n := min(bits, 64)
				m.Printf("%st = r.read_bits(%d)\n%sif r.failed:\n%s\treturn false\n", ind, n, ind, ind)
				m.Printf("%sif t != 0:\n%s\tr.refuse(r.VALUE_OUT_OF_RANGE)\n%s\treturn false\n", ind, ind, ind)
				bits -= n
			}
		case *ir.AlignItem:
			m.Printf("%sif not r.read_align():\n%s\treturn false\n", ind, ind)
		case *ir.Branch:
			// a read zeroes the untaken side to ZERO values, not declared
			// defaults (docs/PACKET-WIRE-ALGORITHM.md §3.1)
			m.Printf("%sif %s:\n", ind, branchCond(item))
			m.emitBranchSide(item.Then, item.Else, ind+"\t")
			m.Printf("%selse:\n", ind)
			m.emitBranchSide(item.Else, item.Then, ind+"\t")
		}
	}
}

func (m *Module) emitBranchSide(taken, untaken []ir.Item, ind string) {
	wrote := false
	for _, f := range branchFields(untaken) {
		m.Printf("%sv.%s = %s\n", ind, MemberName(f.Name), m.ZeroOf(f))
		wrote = true
	}
	if len(taken) > 0 {
		m.emitReadItems(taken, ind)
		wrote = true
	}
	if !wrote {
		m.Printf("%spass\n", ind)
	}
}

func branchFields(items []ir.Item) []*ir.Field {
	var out []*ir.Field
	for _, item := range items {
		switch item := item.(type) {
		case *ir.FieldItem:
			out = append(out, item.F)
		case *ir.Branch:
			out = append(out, branchFields(item.Then)...)
			out = append(out, branchFields(item.Else)...)
		}
	}
	return out
}

func branchCond(b *ir.Branch) string {
	c := "v." + MemberName(b.Cond)
	if b.Neg {
		return "not " + c
	}
	return c
}

// ---- the foundation's packet codecs: bool and the bare unsigned integers ----

func init() {
	foundation.Codecs[KeyBool] = FieldCodec{
		Type: func(*Module, *ir.Field) string { return "bool" },
		Zero: func(*Module, *ir.Field) string { return "false" },
		Default: func(_ *Module, f *ir.Field) string {
			if f.HasDefault && f.DefBool {
				return "true"
			}
			return "false"
		},
		Read: func(m *Module, _ *ir.Field, target, ind string) {
			m.Printf("%st = r.read_bool()\n", ind)
			ReadCommit(m, target, ind)
		},
		Write: func(m *Module, f *ir.Field, val, ind string) {
			m.Printf("%sif typeof(%s) != TYPE_BOOL:\n%s\treturn w.misuse(\"%s is not a bool\")\n", ind, val, ind, f.Name)
			m.Printf("%sif not w.write_bool(%s):\n%s\treturn false\n", ind, val, ind)
		},
	}
	// a bare uintN is N raw bits (SPEC §4.3); a uint64 is its 64-bit pattern
	// in GDScript's signed int, so a value at or past 2^63 is negative there
	foundation.Codecs[KeyUint] = FieldCodec{
		Type: func(*Module, *ir.Field) string { return "int" },
		Zero: func(*Module, *ir.Field) string { return "0" },
		Default: func(_ *Module, f *ir.Field) string {
			if f.HasDefault && f.DefInt != nil {
				return IntLit(f.DefInt)
			}
			return "0"
		},
		Read: func(m *Module, f *ir.Field, target, ind string) {
			m.Printf("%st = r.read_bits(%d)\n", ind, f.Type.Width)
			ReadCommit(m, target, ind)
		},
		Write: func(m *Module, f *ir.Field, val, ind string) {
			m.Printf("%sif typeof(%s) != TYPE_INT:\n%s\treturn w.misuse(\"%s is not an int\")\n", ind, val, ind, f.Name)
			m.Printf("%sif not w.write_bits(%s, %d):\n%s\treturn false\n", ind, val, f.Type.Width, ind)
		},
	}
}

// ReadCommit is the tail of every scalar read: a refused read returns before
// the destination is written (STANDARD.md, "A refused read must leave its
// destination unwritten").
func ReadCommit(m *Module, target, ind string) {
	m.Printf("%sif r.failed:\n%s\treturn false\n%s%s = t\n", ind, ind, ind, target)
}

var (
	minInt64  = big.NewInt(math.MinInt64)
	maxInt64  = big.NewInt(math.MaxInt64)
	mask64    = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 64), big.NewInt(1))
	maxUint64 = mask64
)

// xorSign is bound ^ INT64_MIN over the bound's 64-bit pattern, folded at
// generation time: the signed int an unsigned compare reads.
func xorSign(bound *big.Int) *big.Int {
	bits := new(big.Int).And(bound, mask64).Uint64() ^ (1 << 63)
	return big.NewInt(int64(bits))
}

// ---- literals ----

// IntLit renders an integer as GDScript source: in int64 as itself, past it
// (a uint64 bound or default) as its 64-bit pattern read signed, since a
// GDScript int is int64. INT64_MIN is spelled as an expression, because its
// magnitude is no int64 literal.
func IntLit(v *big.Int) string {
	if v.Cmp(minInt64) < 0 || v.Cmp(maxUint64) > 0 {
		panic(fmt.Sprintf("gdscript: integer literal %s is outside 64 bits", v))
	}
	return IntLit64(new(big.Int).And(v, mask64).Uint64())
}

// IntLit64 renders a 64-bit pattern as GDScript's signed int.
func IntLit64(bits uint64) string {
	s := int64(bits)
	if s == math.MinInt64 {
		return "(-9223372036854775807 - 1)"
	}
	return strconv.FormatInt(s, 10)
}

// FloatLit renders a finite double as a GDScript float literal that parses
// back to the same double: the shortest round-trip digits, always with a
// decimal point or an exponent so it is a float, never an int.
func FloatLit(v float64) string {
	if math.IsInf(v, 0) || math.IsNaN(v) {
		panic("gdscript: non-finite float literal")
	}
	if v == 0 && math.Signbit(v) {
		return "-0.0"
	}
	s := strconv.FormatFloat(v, 'g', -1, 64)
	s = strings.Replace(s, "e+", "e", 1)
	if !strings.ContainsAny(s, ".e") {
		s += ".0"
	}
	return s
}
