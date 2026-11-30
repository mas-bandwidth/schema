package gdscript

import (
	"fmt"
	"strings"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// THE TABLE MODULE (docs/PORT-GDSCRIPT.md, THE TABLE SURFACE). A unit that
// declares tables gets one more module, <Package>Tables.gd: per table an inner
// class holding every field at its default, its DESCRIPTOR (the table as
// data, which runtime/schema_table_frame.gd walks: the frame owns the form
// byte, the body loop, the id table and the skip, and dispatches each field to
// the slot the descriptor names), New<T>, Load<T> and Save<T> over Form 1, and
// LoadFixed<T>/SaveFixed<T> over Form 3's header, which hand the body to slot
// f01. The descriptor is the codec: a slot's table shape adds the descriptor
// facts its runtime needs, never generated code per table.

// TableCodec is one table field shape's storage and descriptor. A slot
// registers one per table construct key it carries ([TableFieldKeys]).
//
//   - Type is the member's GDScript static type ("" for untyped).
//   - Default is a fresh value's member (SPEC §5).
//   - Desc answers extra descriptor entries for the field, as GDScript
//     dictionary source `"key": value` pairs (no braces), or "".
type TableCodec struct {
	Type    func(m *Module, f *ir.Field) string
	Default func(m *Module, f *ir.Field) string
	Desc    func(m *Module, f *ir.Field) string
}

// TableFieldKeys is every table construct key a table-closure field uses: its
// framing's (map, list, keyed or fixed/counted array, optional, pointer,
// blob), its element's or its own kind's, and its declaration facts (a
// default, `| required`, `was`). The FIRST key is the shape that owns the
// field in the descriptor (its slot loads and saves it).
func TableFieldKeys(f *ir.Field) []string {
	var keys []string
	t := f.Type
	switch {
	case t.Kind == ir.TMap:
		keys = append(keys, "table:map")
	case f.Array == ir.ArrayList && t.Pointer:
		keys = append(keys, "table:pointer-list")
	case f.Array == ir.ArrayList:
		keys = append(keys, "table:list")
	case f.KeyEnum != "":
		keys = append(keys, "table:keyed-array")
	case f.Array == ir.ArrayFixed || f.Array == ir.ArrayCounted:
		keys = append(keys, "table:array")
	case t.Optional:
		keys = append(keys, "table:optional")
	case t.Pointer && t.Blob():
		keys = append(keys, "table:blob")
	case t.Pointer:
		keys = append(keys, "table:pointer")
	case t.TextUnbounded():
		keys = append(keys, "table:unbounded-text")
	}
	if k := tableKindKey(f); k != "" && t.Kind != ir.TMap && !(t.Pointer && t.Blob()) && !t.TextUnbounded() {
		keys = append(keys, k)
	}
	if f.HasDefault {
		keys = append(keys, "table:default")
	}
	if f.Required {
		keys = append(keys, "table:required")
	}
	if f.WasName != "" {
		keys = append(keys, "table:rename")
	}
	return keys
}

// TableStructKeys is the table construct keys a table declaration itself
// uses: a rename and an integrity trailer.
func TableStructKeys(st *ir.Struct) []string {
	var keys []string
	if st.WasName != "" {
		keys = append(keys, "table:rename")
	}
	if st.Integrity != "" {
		keys = append(keys, "table:integrity")
	}
	return keys
}

// tableKindKey is the key of a table field's element or own kind.
func tableKindKey(f *ir.Field) string {
	t := f.Type
	switch t.Kind {
	case ir.TBool:
		return "table:" + KeyBool
	case ir.TInt:
		switch {
		case t.Width > 64:
			return "table:wide"
		case t.Signed || t.Timestamp || f.HasIntRange:
			return "table:scalar"
		}
		return "table:" + KeyUint
	case ir.TBits:
		return "table:scalar"
	case ir.TFloat32, ir.TFloat64:
		return "table:float"
	case ir.TFixed:
		return "table:wide"
	case ir.TString, ir.TBytes:
		return "table:text"
	case ir.TNamed:
		switch ref := t.Ref.(type) {
		case *ir.Enum, *ir.Flags:
			return "table:scalar"
		case *ir.Union:
			if ref.HasTableArm() {
				return "table:union-table-arm"
			}
			return "table:union-any-arm"
		case *ir.Struct:
			if ref.IsTable {
				return "table:table-by-value"
			}
			return "table:packet-type"
		}
	}
	return ""
}

// tableCodecFor is the codec of the shape that owns a field.
func tableCodecFor(f *ir.Field) (TableCodec, string) {
	key := TableFieldKeys(f)[0]
	c, err := carrierFor(key)
	if err != nil {
		panic(err)
	}
	codec, ok := c.Table[key]
	if !ok {
		panic(fmt.Sprintf("gdscript: the carrier of %s registered no table codec for it", key))
	}
	return codec, SlotOfKey(key)
}

// TableModuleName is the unit's table module's base name.
func TableModuleName(u *ir.Unit) string { return u.Package + "Tables" }

// emitTables writes the unit's table module.
func (m *Module) emitTables() {
	m.header("the tables of package " + m.Unit.Package)
	m.Printf("const _SchemaFrame = preload(\"schema_table_frame.gd\")\n")
	m.Printf("const _SchemaLoadReport = preload(\"schema_load_report.gd\")\n")
	for _, name := range sortedKeys(m.Unit.Tables) {
		m.emitTable(m.Unit.Tables[name])
	}
	for _, s := range Slots {
		if c, err := s.Carry(); err == nil && c != nil && c.TableFile != nil {
			c.TableFile(m)
		}
	}
}

func (m *Module) emitTable(st *ir.Struct) {
	cls := ClassName(st.Name)
	m.Printf("\n\nclass %s extends RefCounted:\n", cls)
	if len(st.Fields) == 0 {
		m.Printf("\tpass\n")
	}
	for _, f := range st.Fields {
		codec, _ := tableCodecFor(f)
		typ := ""
		if codec.Type != nil {
			typ = codec.Type(m, f)
		}
		if typ != "" {
			typ = ": " + typ
		}
		m.Printf("\tvar %s%s = %s\n", MemberName(f.Name), typ, codec.Default(m, f))
	}

	class := "variable"
	if st.FixedDeclared {
		class = "fixed"
	}
	m.Printf("\n\nconst %sDescriptor := {\n", st.Name)
	m.Printf("\t\"name\": %q,\n\t\"id\": %s,\n\t\"fixed\": %t,\n\t\"class\": %q,\n", st.DeclaredName(), IntLit64(ir.TableWireId(st.WireName())), st.FixedDeclared, class)
	m.Printf("\t\"fields\": [\n")
	var byID []string
	for i, f := range st.Fields {
		codec, slot := tableCodecFor(f)
		id := IntLit64(ir.TableFieldWireId(f))
		entries := []string{
			fmt.Sprintf("\"name\": %q", f.Name),
			fmt.Sprintf("\"member\": %q", MemberName(f.Name)),
			fmt.Sprintf("\"id\": %s", id),
			fmt.Sprintf("\"kind\": %d", ir.TableWireFieldKind(f)),
			fmt.Sprintf("\"slot\": %q", slot),
			fmt.Sprintf("\"default\": %s", codec.Default(m, f)),
		}
		if codec.Desc != nil {
			if extra := codec.Desc(m, f); extra != "" {
				entries = append(entries, extra)
			}
		}
		m.Printf("\t\t{%s},\n", strings.Join(entries, ", "))
		byID = append(byID, fmt.Sprintf("%s: %d", id, i))
	}
	m.Printf("\t],\n\t\"by_id\": {%s},\n}\n", strings.Join(byID, ", "))

	m.Printf("\n\nstatic func New%s() -> %s:\n\treturn %s.new()\n", st.Name, cls, cls)
	m.Printf("\n\n# Load%s reads a Form-1 file; the result's value is the loaded %s.\n", st.Name, cls)
	m.Printf("static func Load%s(bytes: PackedByteArray, report: Variant = null) -> Variant:\n", st.Name)
	m.Printf("\treturn _SchemaFrame.load_form1(%sDescriptor, bytes, %s.new(), report)\n", st.Name, cls)
	m.Printf("\n\n# Save%s writes v as a Form-1 file; the result's value is the bytes.\n", st.Name)
	m.Printf("static func Save%s(v: %s) -> Variant:\n", st.Name, cls)
	m.Printf("\treturn _SchemaFrame.save_form1(%sDescriptor, v)\n", st.Name)
	if st.FixedDeclared {
		m.Printf("\n\nstatic func LoadFixed%s(bytes: PackedByteArray) -> Variant:\n", st.Name)
		m.Printf("\treturn _SchemaFrame.load_form3(%sDescriptor, bytes, %s.new())\n", st.Name, cls)
		m.Printf("\n\nstatic func SaveFixed%s(v: %s) -> Variant:\n", st.Name, cls)
		m.Printf("\treturn _SchemaFrame.save_form3(%sDescriptor, v)\n", st.Name)
	}
}

// the foundation's table shapes: bool (kind 1) and the bare unsigned
// integers (kinds 6..9), which runtime/schema_table_frame.gd loads and saves
func init() {
	foundation.Table["table:"+KeyBool] = TableCodec{
		Type: func(*Module, *ir.Field) string { return "bool" },
		Default: func(_ *Module, f *ir.Field) string {
			if f.HasDefault && f.DefBool {
				return "true"
			}
			return "false"
		},
	}
	foundation.Table["table:"+KeyUint] = TableCodec{
		Type: func(*Module, *ir.Field) string { return "int" },
		Default: func(_ *Module, f *ir.Field) string {
			if f.HasDefault && f.DefInt != nil {
				return IntLit(f.DefInt)
			}
			return "0"
		},
	}
}
