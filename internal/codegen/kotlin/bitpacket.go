package kotlin

import (
	"fmt"
	"strings"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// emitBitPacket handles straight-line bits fields. Check the entire wire tree
// before emitting anything so a branch or array cannot silently lose bytes.
func emitBitPacket(b *strings.Builder, st *ir.Struct) bool {
	if st.IsTable || len(st.Items) == 0 || len(st.Fields) != len(st.Items) {
		return false
	}
	for i, item := range st.Items {
		field, ok := item.(*ir.FieldItem)
		if !ok || field.F != st.Fields[i] || field.F.Array != ir.ArrayNone ||
			field.F.Type.Kind != ir.TBits || field.F.Type.Width < 1 || field.F.Type.Width > 64 || field.F.HasDefault {
			return false
		}
	}
	fmt.Fprintf(b, "class `%s` {\n", st.Name)
	for _, field := range st.Fields {
		fmt.Fprintf(b, "    var `%s`: ULong = 0uL\n", field.Name)
	}
	b.WriteString("}\n")
	fmt.Fprintf(b, "fun `write%s`(writer: schema.kotlin.BitWriter, value: `%s`): Boolean {\n", st.Name, st.Name)
	for _, field := range st.Fields {
		fmt.Fprintf(b, "    if (!writer.bits(value.`%s`, %d)) return false\n", field.Name, field.Type.Width)
	}
	b.WriteString("    return true\n}\n")
	fmt.Fprintf(b, "fun `read%s`(reader: schema.kotlin.BitReader): `%s` {\n", st.Name, st.Name)
	fmt.Fprintf(b, "    val value = `%s`()\n", st.Name)
	for _, field := range st.Fields {
		fmt.Fprintf(b, "    value.`%s` = reader.bits(%d)\n", field.Name, field.Type.Width)
	}
	b.WriteString("    return value\n}\n")
	return true
}
