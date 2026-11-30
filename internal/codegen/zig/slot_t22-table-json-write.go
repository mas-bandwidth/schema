package zig

import (
	"fmt"
	"strings"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// Slot t22-table-json-write: emitter hook. It emits the Zig surface that
// writes a table as canonical JSON (docs/SPEC-TABLES.md §16): one function per
// table, fields in declaration order, each key written by W8 and each value by
// the kind's own spelling (W8..W12). The runtime primitives live in
// runtime/slot_t22-table-json-write.zig; this hook emits the per-table walk
// that calls them.
func emitTableJsonWrite(u *ir.Unit) error {
	_, err := tableJsonWriteSurface(u)
	return err
}

// tableJsonWriteSurface returns the Zig source for the unit's JSON-write
// surface. emitTableJsonWrite is the pre-wired hook; Generate wires this
// surface when the packet skeleton is replaced by a real ir.Unit walk.
func tableJsonWriteSurface(u *ir.Unit) (string, error) {
	var b strings.Builder
	b.WriteString("// generated: canonical JSON writer (docs/SPEC-TABLES.md §16)\n")
	b.WriteString("const t22 = @import(\"slot_t22-table-json-write.zig\");\n\n")
	for _, f := range u.Files {
		for _, t := range f.Tables {
			if err := emitTableJsonWriter(&b, t); err != nil {
				return "", err
			}
		}
	}
	return b.String(), nil
}

// emitTableJsonWriter writes one `<Table>WriteJson` function: an object whose
// members are the table's fields in declaration order (W3).
func emitTableJsonWriter(b *strings.Builder, t *ir.Struct) error {
	fmt.Fprintf(b, "pub fn %sWriteJson(self: *const %s, w: *t22.Writer) t22.Error!void {\n", t.Name, t.Name)
	b.WriteString("    try w.put('{');\n")
	first := true
	for _, f := range t.Fields {
		if err := emitTableFieldJson(b, f, &first, 1); err != nil {
			return err
		}
	}
	b.WriteString("    try w.nl(0);\n")
	b.WriteString("    try w.put('}');\n")
	b.WriteString("    try w.put('\\n');\n")
	b.WriteString("}\n\n")
	return nil
}

// emitTableFieldJson writes one field member: a comma when not first, NL(d+1),
// the key (JsonKey else Name) as a string, `: `, then the value (W3 step 4).
func emitTableFieldJson(b *strings.Builder, f *ir.Field, first *bool, depth int) error {
	key := f.JsonKey
	if key == "" {
		key = f.Name
	}
	if *first {
		*first = false
	} else {
		b.WriteString("    try w.put(',');\n")
	}
	fmt.Fprintf(b, "    try w.nl(%d);\n", depth)
	fmt.Fprintf(b, "    try w.string(%q);\n", key)
	b.WriteString("    try w.raw(\": \");\n")
	if err := emitFieldValueJson(b, f); err != nil {
		return err
	}
	return nil
}

// emitFieldValueJson writes the value spelling for one field's kind. The
// scalar leaves — the integer, float, bool, string and bytes spellings of
// §16.14 — are emitted; a composite construct (array, map, fixed, a named
// table/union/flags, a pointer, an optional, a timestamp) belongs to another
// slot and is refused by name until that slot lands.
func emitFieldValueJson(b *strings.Builder, f *ir.Field) error {
	t := f.Type
	ref := "self." + f.Name
	switch t.Kind {
	case ir.TInt, ir.TBits:
		if t.Timestamp {
			return errUnported("t22-table-json-write: timestamp")
		}
		wide := t.Width > 32
		if t.Signed {
			fmt.Fprintf(b, "    try w.intSigned(%s, %v);\n", ref, wide)
		} else {
			fmt.Fprintf(b, "    try w.intUnsigned(%s, %v);\n", ref, wide)
		}
	case ir.TBool:
		fmt.Fprintf(b, "    try w.bool(%s);\n", ref)
	case ir.TFloat32:
		fmt.Fprintf(b, "    try w.float(@floatCast(%s));\n", ref)
	case ir.TFloat64:
		fmt.Fprintf(b, "    try w.float(%s);\n", ref)
	case ir.TString:
		fmt.Fprintf(b, "    try w.string(%s);\n", ref)
	case ir.TBytes:
		fmt.Fprintf(b, "    try w.base64(%s);\n", ref)
	default:
		return fmt.Errorf("zig: t22-table-json-write cannot emit field %q of kind %v yet", f.Name, t.Kind)
	}
	return nil
}
