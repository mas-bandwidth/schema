package odin

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// Slot p05-int128-fixed: emitter hook for the 128-bit integer family and fixed
// point (docs/PACKET-WIRE-ALGORITHM.md §2.4, §3.3). It emits, for every
// int128 / uint128 / fixed / ufixed field in the unit, the read and write
// functions that ride the schema_runtime primitives with the field's declared
// bounds. Bare int128 and ranged uint128 are refused by the checker before
// this hook runs; the field kinds here are exactly the ones SPEC §4.3 carries.

// p05Emitted holds the Odin source the last emitInt128Fixed call produced. The
// slot's test reads it directly until the full Generate merges the per-slot
// emitters into one module.
var p05Emitted string

func emitInt128Fixed(u *ir.Unit) error {
	var b strings.Builder
	b.WriteString("package schema_runtime\n\n")
	for _, f := range u.Files {
		for _, d := range f.Decls {
			st, ok := d.(*ir.Struct)
			if !ok {
				continue
			}
			for _, fld := range st.Fields {
				if !isP05Field(fld) {
					continue
				}
				emitP05Field(&b, st.Name, fld)
			}
		}
	}
	p05Emitted = b.String()
	return nil
}

func isP05Field(f *ir.Field) bool {
	if f.Type.Kind == ir.TFixed {
		return true
	}
	return f.Type.Kind == ir.TInt && f.Type.Width == 128
}

// p05Primitive returns the read/write primitive pair and the Odin scalar type
// the field's raw value rides, by its kind and signedness.
func p05Primitive(f *ir.Field) (put, get, scalar string) {
	switch {
	case f.Type.Kind == ir.TFixed && f.Type.Signed:
		return "put_fixed", "get_fixed", "i128"
	case f.Type.Kind == ir.TFixed:
		return "put_ufixed", "get_ufixed", "u128"
	case f.Type.Signed:
		return "put_int128", "get_int128", "i128"
	default:
		return "put_uint128", "get_uint128", "u128"
	}
}

func emitP05Field(b *strings.Builder, structName string, f *ir.Field) {
	put, get, scalar := p05Primitive(f)

	var decl string
	switch {
	case f.Type.Kind == ir.TFixed:
		decl = fmt.Sprintf("%s(%d,%d)", fixedSpelling(f), f.Type.IntBits, f.Type.FracBits)
	case f.Type.Signed:
		decl = "int128"
	default:
		decl = "uint128"
	}
	if f.Array != ir.ArrayNone {
		decl = fmt.Sprintf("%s [array %d]", decl, f.ArrayBound)
	}

	bareUint128 := f.Type.Kind == ir.TInt && !f.Type.Signed
	if bareUint128 {
		fmt.Fprintf(b, "// %s.%s — %s\n", structName, f.Name, decl)
	} else {
		fmt.Fprintf(b, "// %s.%s — %s | min = %s, max = %s\n",
			structName, f.Name, decl, odinBigInt(f.IntMin), odinBigInt(f.IntMax))
	}
	fmt.Fprintf(b, "read_%s_%s :: proc(r: ^Read_Stream) -> (%s, Packet_Error) {\n",
		structName, f.Name, scalar)
	switch f.Type.Kind {
	case ir.TFixed:
		fmt.Fprintf(b, "\treturn %s(r, %s, %s, %d)\n", get, odinBigInt(f.IntMin), odinBigInt(f.IntMax), f.Type.FracBits)
	case ir.TInt:
		if f.Type.Signed {
			fmt.Fprintf(b, "\treturn %s(r, %s, %s)\n", get, odinBigInt(f.IntMin), odinBigInt(f.IntMax))
		} else {
			fmt.Fprintf(b, "\treturn %s(r)\n", get)
		}
	}
	b.WriteString("}\n\n")

	fmt.Fprintf(b, "write_%s_%s :: proc(w: ^Write_Stream, raw: %s) {\n",
		structName, f.Name, scalar)
	switch f.Type.Kind {
	case ir.TFixed:
		fmt.Fprintf(b, "\t%s(w, raw, %s, %s, %d)\n", put, odinBigInt(f.IntMin), odinBigInt(f.IntMax), f.Type.FracBits)
	case ir.TInt:
		if f.Type.Signed {
			fmt.Fprintf(b, "\t%s(w, raw, %s, %s)\n", put, odinBigInt(f.IntMin), odinBigInt(f.IntMax))
		} else {
			fmt.Fprintf(b, "\t%s(w, raw)\n", put)
		}
	}
	b.WriteString("}\n\n")
}

func fixedSpelling(f *ir.Field) string {
	if f.Type.Signed {
		return "fixed"
	}
	return "ufixed"
}

// odinBigInt renders an IR bound as an Odin integer literal. Bounds are signed
// whole units for fixed and int128; uint128 has no range. Values the Odin
// default integer literal can hold render as decimal; a wider int128 bound
// renders as an i128-cast hex magnitude, which is exact at any width the
// checker admits.
func odinBigInt(v *big.Int) string {
	if v == nil {
		return "0"
	}
	if v.IsInt64() {
		return v.String()
	}
	neg := v.Sign() < 0
	mag := new(big.Int).Abs(v)
	s := "i128(0x" + mag.Text(16) + ")"
	if neg {
		s = "-" + s
	}
	return s
}
