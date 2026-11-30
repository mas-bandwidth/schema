package fsharp

import (
	"errors"
	"fmt"
	"strings"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// FieldCodec is one packet construct's emitter: the F# storage of one value, its
// birth value, and the statements that write and read it. A card's slot registers
// one per construct it carries (docs/PORT-FSHARP.md, THE CARD MAP).
type FieldCodec struct {
	// Type is the F# storage type of field f (for an array construct, the array).
	Type func(g *Gen, f *ir.Field) string
	// Init is the expression a fresh value holds (SPEC §5): the specified default
	// where one is declared, the zero form otherwise.
	Init func(g *Gen, f *ir.Field) string
	// Write emits the statements that write the value at expr through `w`.
	Write func(g *Gen, b *Body, f *ir.Field, expr string)
	// Read emits the statements that read one value through `r` into place, an
	// assignable F# expression (`v.Health`, `arr.[i]`).
	Read func(g *Gen, b *Body, f *ir.Field, place string)
}

// ItemCodec is one storage-less wire item's emitter (const, reserved, align, an if
// branch): the statements that write and read it inside a type's Write and Read,
// where `w`, `r` and `v` are in scope.
type ItemCodec struct {
	Write func(g *Gen, b *Body, st *ir.Struct, it ir.Item) error
	Read  func(g *Gen, b *Body, st *ir.Struct, it ir.Item) error
}

// DeclEmitter emits a whole declaration that is not a `type` (a const, an enum, a
// flags set, a union) into its file's namespace.
type DeclEmitter func(g *Gen, b *Body, d ir.Decl) error

// TableFieldCodec is one table construct's emitter: the F# storage of the field, its
// birth value, and the declaration FACTS its runtime KindCodec reads from the
// descriptor (a bound, a range, an element kind). The payload itself is the runtime
// slot's (runtime/slot_t*.fs puts a KindCodec in the Dispatch).
type TableFieldCodec struct {
	Type  func(g *Gen, f *ir.Field) string
	Init  func(g *Gen, f *ir.Field) string
	Facts func(g *Gen, f *ir.Field) map[string]string
}

// Registry is what the slots installed: every construct some slot carries.
type Registry struct {
	fields      map[string]FieldCodec
	items       map[string]ItemCodec
	decls       map[string]DeclEmitter
	tableFields map[string]TableFieldCodec
	tableAbout  map[string]bool // table-level constructs a slot carries (defaults-renames, fixed-form)
	unported    []string        // slots whose install answered errUnported, in slot order
}

// NewRegistry is an empty registry: what a unit generates with no slot installed.
func NewRegistry() *Registry {
	return &Registry{
		fields:      map[string]FieldCodec{},
		items:       map[string]ItemCodec{},
		decls:       map[string]DeclEmitter{},
		tableFields: map[string]TableFieldCodec{},
		tableAbout:  map[string]bool{},
	}
}

// Field registers the packet construct's codec; a construct registered twice panics.
func (r *Registry) Field(construct string, c FieldCodec) {
	mustNew(construct, r.fields[construct].Type != nil)
	r.fields[construct] = c
}

// Item registers a storage-less item's codec.
func (r *Registry) Item(construct string, c ItemCodec) {
	mustNew(construct, r.items[construct].Write != nil)
	r.items[construct] = c
}

// Decl registers a declaration emitter.
func (r *Registry) Decl(construct string, e DeclEmitter) {
	mustNew(construct, r.decls[construct] != nil)
	r.decls[construct] = e
}

// TableField registers a table construct's codec.
func (r *Registry) TableField(construct string, c TableFieldCodec) {
	mustNew(construct, r.tableFields[construct].Type != nil)
	r.tableFields[construct] = c
}

// TableAbout registers a table-level construct (a table's `was`, a field default,
// the fixed form of a `fixed table`).
func (r *Registry) TableAbout(construct string) {
	mustNew(construct, r.tableAbout[construct])
	r.tableAbout[construct] = true
}

func mustNew(construct string, exists bool) {
	if exists {
		panic("fsharp: construct " + construct + " is registered twice")
	}
	if _, ok := constructSlot[construct]; !ok {
		panic("fsharp: construct " + construct + " is not in the construct table (registry.go)")
	}
}

func (r *Registry) hasField(c string) bool      { return r.fields[c].Type != nil }
func (r *Registry) hasItem(c string) bool       { return r.items[c].Write != nil }
func (r *Registry) hasDecl(c string) bool       { return r.decls[c] != nil }
func (r *Registry) hasTableField(c string) bool { return r.tableFields[c].Type != nil }

// Unported is every slot whose install answered errUnported, in slot order.
func (r *Registry) Unported() []string { return append([]string(nil), r.unported...) }

// errUnportedT is a slot that has not landed: its install's whole answer at base.
type errUnportedT struct{ slot string }

func (e errUnportedT) Error() string { return "unimplemented: " + e.slot }

// errUnported is what a slot's install returns until its card lands.
func errUnported(slot string) error { return errUnportedT{slot} }

// IsUnported reports whether err is a slot's errUnported.
func IsUnported(err error) bool {
	var u errUnportedT
	return errors.As(err, &u)
}

// THE CONSTRUCTS, each with the slot that carries it. The packet constructs are what
// FieldConstructs, ItemConstruct and DeclConstruct answer; the table constructs are
// TableConstructs's. A construct is the unit a slot registers and a refusal names.
const (
	// packet
	CConstDecl       = "const-decl"
	CEnum            = "enum"
	CFlags           = "flags"
	CConstItem       = "const"
	CBits            = "bits"
	CBool            = "bool"
	CInt             = "int"
	CReserved        = "reserved"
	CRangedInt       = "ranged-int"
	CFloat           = "float"
	CCompressedFloat = "compressed-float"
	CInt128          = "int128"
	CFixed           = "fixed"
	CString          = "string"
	CBytes           = "bytes"
	CArrayFixed      = "array-fixed"
	CArrayCounted    = "array-counted"
	CType            = "type"
	CUnion           = "union"
	CBranch          = "branch"
	CAlign           = "align"
	// table
	TScalar         = "table-scalar"
	TEnum           = "table-enum"
	TFloat          = "table-float"
	TWide           = "table-int128-fixed"
	TText           = "table-text"
	TBlob           = "table-blob"
	TByValue        = "table-by-value"
	TPointer        = "table-pointer"
	TArray          = "table-array"
	TList           = "table-list"
	TPointerList    = "table-pointer-list"
	TKeyed          = "table-keyed-array"
	TMap            = "table-map"
	TOptional       = "table-optional"
	TUnionTableArm  = "table-union-table-arm"
	TUnionAnyArm    = "table-union-any-arm"
	TPacketType     = "table-packet-type"
	TDefaultsRename = "table-defaults-renames"
	TFixedForm      = "table-fixed-form"
)

// constructSlot is every construct's slot (docs/PORT-FSHARP.md, THE CARD MAP).
var constructSlot = map[string]string{
	CConstDecl: "p01-const-enum-flags", CEnum: "p01-const-enum-flags", CFlags: "p01-const-enum-flags", CConstItem: "p01-const-enum-flags",
	CBits: "p02-int-bits", CBool: "p02-int-bits", CInt: "p02-int-bits", CReserved: "p02-int-bits",
	CRangedInt: "p03-ranged-int",
	CFloat:     "p04-floats-compressed", CCompressedFloat: "p04-floats-compressed",
	CInt128: "p05-int128-fixed", CFixed: "p05-int128-fixed",
	CString: "p06-strings-bytes", CBytes: "p06-strings-bytes",
	CArrayFixed: "p07-packet-arrays", CArrayCounted: "p07-packet-arrays",
	CType: "p08-packet-structs-unions", CUnion: "p08-packet-structs-unions", CBranch: "p08-packet-structs-unions", CAlign: "p08-packet-structs-unions",

	TScalar: "t01-table-scalars", TEnum: "t01-table-scalars",
	TFloat:   "t02-table-floats",
	TWide:    "t03-table-int128-fixed",
	TText:    "t04-table-strings-bytes",
	TBlob:    "t05-table-blobs",
	TByValue: "t06-table-by-value-pointers", TPointer: "t06-table-by-value-pointers",
	TArray:          "t07-table-fixed-counted-arrays",
	TList:           "t08-table-unbounded-lists",
	TPointerList:    "t09-table-pointer-lists",
	TKeyed:          "t10-table-keyed-arrays",
	TMap:            "t11-table-maps",
	TOptional:       "t12-table-optionals",
	TUnionTableArm:  "t13-table-unions-table-arms",
	TUnionAnyArm:    "t14-table-unions-any-arm",
	TPacketType:     "t15-table-packet-types",
	TDefaultsRename: "t17-table-defaults-renames",
	TFixedForm:      "f01-fixed-form-core",
}

// SlotOf is the slot that carries a construct.
func SlotOf(construct string) string {
	if s, ok := constructSlot[construct]; ok {
		return s
	}
	return "no slot"
}

// ValueConstruct is the construct of one VALUE of a packet field, its array form aside.
func ValueConstruct(f *ir.Field) string {
	t := f.Type
	switch t.Kind {
	case ir.TInt:
		if t.Width == 128 {
			return CInt128
		}
		if f.HasIntRange {
			return CRangedInt
		}
		return CInt
	case ir.TBits:
		return CBits
	case ir.TBool:
		return CBool
	case ir.TFloat32, ir.TFloat64:
		if f.HasFloatRange {
			return CCompressedFloat
		}
		return CFloat
	case ir.TString:
		return CString
	case ir.TBytes:
		return CBytes
	case ir.TFixed:
		return CFixed
	case ir.TNamed:
		switch t.Ref.(type) {
		case *ir.Enum:
			return CEnum
		case *ir.Flags:
			return CFlags
		case *ir.Union:
			return CUnion
		default:
			return CType
		}
	}
	return "unknown-kind"
}

// FieldConstructs is every construct a packet field uses, the OUTERMOST first: the
// construct whose codec the shell calls (an array's), then its element's.
func FieldConstructs(f *ir.Field) []string {
	v := ValueConstruct(f)
	switch f.Array {
	case ir.ArrayFixed:
		return []string{CArrayFixed, v}
	case ir.ArrayCounted:
		return []string{CArrayCounted, v}
	}
	return []string{v}
}

// ItemConstruct is a storage-less item's construct.
func ItemConstruct(it ir.Item) string {
	switch it.(type) {
	case *ir.Branch:
		return CBranch
	case *ir.ConstItem:
		return CConstItem
	case *ir.ReservedItem:
		return CReserved
	case *ir.AlignItem:
		return CAlign
	}
	return ""
}

// DeclConstruct is the construct a non-`type` declaration needs, "" for a `type`
// (the shell is the foundation's).
func DeclConstruct(d ir.Decl) string {
	switch d.(type) {
	case *ir.Const:
		return CConstDecl
	case *ir.Enum:
		return CEnum
	case *ir.Flags:
		return CFlags
	case *ir.Union:
		return CUnion
	}
	return ""
}

// TableConstructs is every construct a table field uses, the OUTERMOST first: the
// construct whose codec stores the field, then what its element or value needs.
func TableConstructs(f *ir.Field) []string {
	out := tableConstructs(f)
	if f.HasDefault || f.WasName != "" {
		out = append(out, TDefaultsRename)
	}
	return out
}

func tableConstructs(f *ir.Field) []string {
	var out []string
	t := f.Type
	if t.Optional {
		out = append(out, TOptional)
	}
	switch {
	case t.Kind == ir.TMap:
		out = append(out, TMap)
		if f.MapEntry != nil {
			for _, ef := range f.MapEntry.Fields {
				out = append(out, TableConstructs(ef)...)
			}
		}
		return out
	case t.Blob():
		return append(out, TBlob)
	case f.Array == ir.ArrayList:
		if t.Pointer {
			out = append(out, TPointerList)
		} else {
			out = append(out, TList)
		}
	case f.Array == ir.ArrayFixed && f.KeyEnum != "":
		out = append(out, TKeyed)
	case f.Array != ir.ArrayNone:
		out = append(out, TArray)
	}
	return append(out, tableValue(f))
}

func tableValue(f *ir.Field) string {
	t := f.Type
	switch t.Kind {
	case ir.TInt:
		if t.Width == 128 {
			return TWide
		}
		return TScalar
	case ir.TBits, ir.TBool:
		return TScalar
	case ir.TFloat32, ir.TFloat64:
		return TFloat
	case ir.TFixed:
		return TWide
	case ir.TString, ir.TBytes:
		return TText
	case ir.TNamed:
		switch ref := t.Ref.(type) {
		case *ir.Enum, *ir.Flags:
			return TEnum
		case *ir.Union:
			if ref.HasTableArm() {
				return TUnionTableArm
			}
			return TUnionAnyArm
		case *ir.Struct:
			if t.Pointer {
				return TPointer
			}
			if ref.IsTable {
				return TByValue
			}
			return TPacketType
		}
	}
	return "unknown-kind"
}

// missing is a refusal's clause naming a construct and its slot.
func missing(construct string) string {
	return fmt.Sprintf("construct %s, which the fsharp target does not carry yet (slot %s)", construct, SlotOf(construct))
}

// slotPascal is a slot ID's Pascal spelling: p03-ranged-int -> P03RangedInt.
func slotPascal(id string) string {
	var b strings.Builder
	for _, part := range strings.Split(id, "-") {
		if part == "" {
			continue
		}
		b.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return b.String()
}
