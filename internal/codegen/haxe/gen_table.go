package haxe

import (
	"encoding/hex"
	"fmt"
	"math/big"
	"sort"
	"strings"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// THE TABLE SURFACE (docs/SPEC-TABLES.md §2, §3). The foundation emits, for
// every table of the closure, its class (each member born at its declared
// default) and its DESCRIPTOR, the data the runtime's form-1 frame
// (runtime/schemahx/Form1.hx) walks:
//
//	DESC:TableDesc            the table's name, id and fields
//	save(v):Bytes             the variable form, form byte 1 (§3); a fixed table's is form 3 (§3.4)
//	load(data, report)        the strict read; null on a refusal, report.refused says which
//
// The frame owns the form byte, the body's field loop and terminator, the id
// table (intern, first-use order, resolve), the canonical LEB128, the skip of
// a field this build cannot name, and the report; every FIELD's payload is
// its slot's (TableFieldSlot), dispatched by the descriptor's slot number
// through Slots.hx. A field whose storage the foundation does not map (a
// pointer, a blob, a list, a map, an optional, a table-closure union) takes
// its member from its slot's TableStorage.

// emitTable writes one table's class.
func emitTable(g *Gen, m *Module, t *ir.Struct) error {
	m.Printf("%s", ir.DocComment(t.Doc, "", "//"))
	m.Printf("class %s {\n", t.Name)
	claimed := map[string]string{}
	var inits []string
	for _, f := range t.Fields {
		name := MemberName(f)
		if prev, dup := claimed[name]; dup {
			return fmt.Errorf("haxe: table %s: the member %s is claimed by both %s and field %s; rename one", t.Name, name, prev, f.Name)
		}
		claimed[name] = "field " + f.Name
		m.Printf("%s", ir.DocComment(f.Doc, "\t", "//"))
		if foundationStores(f) {
			m.Printf("\tpublic var %s:%s;\n", name, FieldType(f))
			for _, aux := range auxMembers(f) {
				if prev, dup := claimed[aux.name]; dup {
					return fmt.Errorf("haxe: table %s: the member %s is claimed by both %s and the extent of field %s; rename one", t.Name, aux.name, prev, f.Name)
				}
				claimed[aux.name] = "the extent of field " + f.Name
				m.Printf("\tpublic var %s:%s;\n", aux.name, aux.typ)
			}
			var b Module
			emitInit(&b, f, "\t\t")
			inits = append(inits, b.b.String())
			continue
		}
		slot := TableFieldSlot(f)
		st, ok := g.tableStorage[slot]
		if !ok {
			return fmt.Errorf("haxe: table %s.%s: %s installed no table storage", t.Name, f.Name, slot)
		}
		typ, init, err := st(t, f)
		if err != nil {
			return err
		}
		m.Printf("\tpublic var %s:%s;\n", name, typ)
		inits = append(inits, fmt.Sprintf("\t\t%s = %s;\n", name, init))
	}
	m.Printf("\n\tpublic function new() {\n%s\t}\n", strings.Join(inits, ""))
	desc, err := tableDesc(g, t)
	if err != nil {
		return err
	}
	m.Printf("\n\t// DESC is the table's descriptor: the data the form-1 frame walks.\n")
	m.Printf("\tpublic static final DESC:TableDesc = %s;\n\n", desc)
	if t.FixedDeclared {
		m.Printf("\t// save writes the fixed form, form byte 3 (docs/SPEC-TABLES.md §3.4).\n")
		m.Printf("\tpublic static function save(v:%s):Bytes {\n\t\treturn Form3.save(DESC, v);\n\t}\n\n", t.Name)
		m.Printf("\t// load is the fixed form's strict read: null on a refusal (report.refused).\n")
		m.Printf("\tpublic static function load(data:Bytes, report:LoadReport):Null<%s> {\n\t\treturn cast Form3.load(DESC, data, report);\n\t}\n", t.Name)
	} else {
		m.Printf("\t// save writes the variable form, form byte 1 (docs/SPEC-TABLES.md §3).\n")
		m.Printf("\tpublic static function save(v:%s):Bytes {\n\t\treturn Form1.save(DESC, v);\n\t}\n\n", t.Name)
		m.Printf("\t// load is the variable form's strict read: null on a refusal (report.refused).\n")
		m.Printf("\tpublic static function load(data:Bytes, report:LoadReport):Null<%s> {\n\t\treturn cast Form1.load(DESC, data, report);\n\t}\n", t.Name)
	}
	for _, text := range g.members[t.Name] {
		m.Printf("\n%s", text)
	}
	m.Printf("}\n\n")
	return nil
}

// tableDesc is the Haxe literal of a table's descriptor.
func tableDesc(g *Gen, t *ir.Struct) (string, error) {
	var fields []string
	for _, f := range t.Fields {
		d, err := fieldDesc(g, t, f)
		if err != nil {
			return "", err
		}
		fields = append(fields, "\t\t\t"+d)
	}
	list := "[]"
	if len(fields) > 0 {
		list = "[\n" + strings.Join(fields, ",\n") + "\n\t\t]"
	}
	return fmt.Sprintf("{\n\t\tname: %q,\n\t\tid: %s,\n\t\tfixed: %v,\n\t\tintegrity: %q,\n\t\tmake: () -> new %s(),\n\t\tfields: %s\n\t}",
		t.DeclaredName(), int64Lit(new(big.Int).SetUint64(ir.TableWireId(t.WireName()))), t.FixedDeclared, t.Integrity, t.Name, list), nil
}

// fieldDesc is one field's descriptor literal: every key present, null where
// the shape has no such fact, so a runtime reads a slot and never asks
// whether it exists (FieldDesc in runtime/schemahx/TableDesc.hx).
func fieldDesc(g *Gen, t *ir.Struct, f *ir.Field) (string, error) {
	slot := TableFieldSlot(f)
	kv := []string{
		fmt.Sprintf("name: %q", f.Name),
		fmt.Sprintf("member: %q", MemberName(f)),
		fmt.Sprintf("id: %s", int64Lit(new(big.Int).SetUint64(ir.TableFieldWireId(f)))),
		fmt.Sprintf("kind: %d", ir.TableFieldKind(f)),
		fmt.Sprintf("elem: %d", ir.TableElemKind(f)),
		fmt.Sprintf("slot: %d", slotIndex(slot)),
		fmt.Sprintf("width: %d", f.Type.Width),
		fmt.Sprintf("signed: %v", f.Type.Signed),
		fmt.Sprintf("frac: %d", f.Type.FracBits),
		fmt.Sprintf("size: %d", f.Type.Size),
		fmt.Sprintf("bound: %d", f.ArrayBound),
		fmt.Sprintf("min: %d", f.ArrayMin),
		fmt.Sprintf("required: %v", f.Required),
		fmt.Sprintf("deprecated: %v", f.Deprecated),
		fmt.Sprintf("optional: %v", f.Type.Optional),
	}
	if f.HasIntRange && f.Type.Width <= 64 {
		kv = append(kv, "lo: "+int64Lit(f.IntMin), "hi: "+int64Lit(f.IntMax))
	} else {
		kv = append(kv, "lo: null", "hi: null")
	}
	if f.HasFloatRange {
		kv = append(kv, "fmin: "+floatLit(f.FMin), "fmax: "+floatLit(f.FMax), "res: "+floatLit(f.Resolution), fmt.Sprintf("steps: %d", f.Steps))
	} else {
		kv = append(kv, "fmin: null", "fmax: null", "res: null", "steps: null")
	}
	kv = append(kv, "def: "+descDefault(f))
	ref, variants := "null", "null"
	if f.Type.Kind == ir.TNamed {
		ref = fmt.Sprintf("%q", f.Type.Name)
		if e, ok := f.Type.Ref.(*ir.Enum); ok {
			ids := make([]string, len(e.Variants))
			for i := range e.Variants {
				ids[i] = int64Lit(new(big.Int).SetUint64(ir.TableWireId(e.VariantWireName(i))))
			}
			variants = "[" + strings.Join(ids, ", ") + "]"
		}
	}
	if f.IsMap() {
		ref = fmt.Sprintf("%q", f.MapEntry.Name)
	}
	kv = append(kv, "ref: "+ref, "variants: "+variants)
	desc := "null"
	if f.Type.Kind == ir.TNamed {
		if st, ok := f.Type.Ref.(*ir.Struct); ok && st.IsTable {
			desc = "() -> " + st.Name + ".DESC"
		}
	}
	if f.IsMap() {
		desc = "() -> " + f.MapEntry.Name + ".DESC"
	}
	kv = append(kv, "desc: "+desc)
	facts := "null"
	if tf, ok := g.tableFacts[slot]; ok {
		s, err := tf(t, f)
		if err != nil {
			return "", err
		}
		if s != "" {
			facts = "{" + s + "}"
		}
	}
	kv = append(kv, "facts: "+facts)
	return "{" + strings.Join(kv, ", ") + "}", nil
}

// descDefault is the descriptor's `def`: the field's declared default as a
// value of its storage (Bytes for string(N) and bytes(N)), null when the field
// declares none.
func descDefault(f *ir.Field) string {
	if !f.HasDefault || f.Array != ir.ArrayNone {
		return "null"
	}
	if f.Type.Kind == ir.TString || f.Type.Kind == ir.TBytes {
		return fmt.Sprintf("Bytes.ofHex(%q)", hex.EncodeToString(f.DefBytes))
	}
	if !foundationStores(f) {
		return "null"
	}
	return DefaultValue(f)
}

// placedTables is every table of the closure in the module it is emitted
// in: a declared table in its file's, a generated one (a map entry, a text
// list's element) in the module of the table that generated it.
func placedTables(g *Gen) map[string][]*ir.Struct {
	out := map[string][]*ir.Struct{}
	seen := map[string]bool{}
	for _, f := range g.Unit.Files {
		for _, t := range f.Tables {
			out[f.Base] = append(out[f.Base], t)
			seen[t.Name] = true
		}
	}
	var rest []string
	for n := range g.Unit.Tables {
		if !seen[n] {
			rest = append(rest, n)
		}
	}
	sort.Strings(rest)
	for _, n := range rest {
		t := g.Unit.Tables[n]
		home := g.Unit.Files[0].Base
		if holder, _, ok := strings.Cut(t.MapEntryOf, "."); ok {
			home = g.ModuleOf(holder)
		}
		out[home] = append(out[home], t)
	}
	return out
}
