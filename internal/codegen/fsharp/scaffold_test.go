package fsharp

import (
	"fmt"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// THE TEST-ONLY SCAFFOLDS (docs/PORT-FSHARP.md, REMAINING 1(b)). A slot gate
// generates a unit whose closure uses the slot's construct and only scaffold
// constructs besides, so the gate does not wait on another slot's card. Two
// scaffolds exist, one per surface the gates stand on:
//
//   - p02-int-bits: the packet scalars — bits(N), bool, the bare integers,
//     reserved(N). Their F# half is the CORE runtime alone (Writer.Bits/Bool/Int,
//     Reader.Bits/Bool/Int), so no F# scaffold file is needed for them: the
//     `--scaffold p02` selection is a no-op in the harness.
//   - t01-table-scalars: the table scalar kinds — bool, the integers up to 64
//     bits, bits and timestamp. Their F# half is test/fsharp/Scaffold/T01.fs,
//     which installs a KindCodec per scalar kind into the shared Dispatch.
//
// Each installs the construct's real codec under its construct name, so a slot
// that lands beside it emits and runs as it will when the scaffold's own card
// replaces it. The scaffold is TEST-ONLY: it lives in a _test.go file and a
// Scaffold/*.fs file, never in the slot's own three files, and a card that
// carries the construct does not need it.

// installScaffoldP02 registers the p02 packet scalars' codecs into r.
func installScaffoldP02(r *Registry) {
	r.Field(CBits, FieldCodec{
		Type: func(g *Gen, f *ir.Field) string { return "uint64" },
		Init: func(g *Gen, f *ir.Field) string { return "0UL" },
		Write: func(g *Gen, b *Body, f *ir.Field, expr string) {
			b.Line("w.Bits(uint64 (%s), %d)", expr, f.Type.Width)
		},
		Read: func(g *Gen, b *Body, f *ir.Field, place string) {
			b.Line("%s <- r.Bits(%d)", place, f.Type.Width)
		},
	})
	r.Field(CBool, FieldCodec{
		Type: func(g *Gen, f *ir.Field) string { return "bool" },
		Init: func(g *Gen, f *ir.Field) string { return "false" },
		Write: func(g *Gen, b *Body, f *ir.Field, expr string) {
			b.Line("w.Bool(%s)", expr)
		},
		Read: func(g *Gen, b *Body, f *ir.Field, place string) {
			b.Line("%s <- r.Bool()", place)
		},
	})
	r.Field(CInt, FieldCodec{
		Type: scaffoldIntType,
		Init: scaffoldIntInit,
		Write: func(g *Gen, b *Body, f *ir.Field, expr string) {
			if f.Type.Signed {
				if f.Type.Width <= 32 {
					b.Line("w.Int(int (%s), %d, %d)", expr, scaffoldIntMin(f.Type.Width), scaffoldIntMax(f.Type.Width))
				} else {
					b.Line("w.Int64(int64 (%s), %dL, %dL)", expr, scaffoldIntMin(f.Type.Width), scaffoldIntMax(f.Type.Width))
				}
			} else {
				b.Line("w.Bits(uint64 (%s), %d)", expr, f.Type.Width)
			}
		},
		Read: func(g *Gen, b *Body, f *ir.Field, place string) {
			if f.Type.Signed {
				if f.Type.Width <= 32 {
					b.Line("%s <- r.Int(%d, %d)", place, scaffoldIntMin(f.Type.Width), scaffoldIntMax(f.Type.Width))
				} else {
					b.Line("%s <- r.Int64(%dL, %dL)", place, scaffoldIntMin(f.Type.Width), scaffoldIntMax(f.Type.Width))
				}
			} else {
				b.Line("%s <- r.Bits(%d)", place, f.Type.Width)
			}
		},
	})
	r.Item(CReserved, ItemCodec{
		Write: func(g *Gen, b *Body, st *ir.Struct, it ir.Item) error {
			b.Line("w.Bits(0UL, %d)", it.(*ir.ReservedItem).Bits)
			return nil
		},
		Read: func(g *Gen, b *Body, st *ir.Struct, it ir.Item) error {
			n := it.(*ir.ReservedItem).Bits
			b.Line("if r.Bits(%d) <> 0UL then r.Reject()", n)
			return nil
		},
	})
}

// scaffoldIntType is the F# storage type of a bare integer field.
func scaffoldIntType(g *Gen, f *ir.Field) string {
	return scaffoldIntFSharp(f.Type.Signed, f.Type.Width)
}

func scaffoldIntInit(g *Gen, f *ir.Field) string {
	return scaffoldIntLit(f.Type.Signed, f.Type.Width, 0)
}

func scaffoldIntMin(width int) int {
	if width >= 64 {
		return int(-1 << 63)
	}
	return int(-(1 << (width - 1)))
}

func scaffoldIntMax(width int) int {
	if width >= 64 {
		return int(1<<63 - 1)
	}
	return int(1<<(width-1) - 1)
}

// scaffoldIntFSharp is the F# spelling of an integer storage type.
func scaffoldIntFSharp(signed bool, width int) string {
	if signed {
		switch {
		case width <= 8:
			return "sbyte"
		case width <= 16:
			return "int16"
		case width <= 32:
			return "int"
		default:
			return "int64"
		}
	}
	switch {
	case width <= 8:
		return "byte"
	case width <= 16:
		return "uint16"
	case width <= 32:
		return "uint32"
	default:
		return "uint64"
	}
}

// scaffoldIntLit is an F# integer literal of value v in the given storage.
func scaffoldIntLit(signed bool, width, v int) string {
	u := uint64(v)
	if signed {
		switch {
		case width <= 8:
			return fmt.Sprintf("%dy", int8(v))
		case width <= 16:
			return fmt.Sprintf("%ds", int16(v))
		case width <= 32:
			return fmt.Sprintf("%d", int32(v))
		default:
			return fmt.Sprintf("%dL", v)
		}
	}
	switch {
	case width <= 8:
		return fmt.Sprintf("%duy", uint8(u))
	case width <= 16:
		return fmt.Sprintf("%dus", uint16(u))
	case width <= 32:
		return fmt.Sprintf("%du", uint32(u))
	default:
		return fmt.Sprintf("%dUL", u)
	}
}

// installScaffoldT01 registers the t01 table scalars' codec into r: the F#
// storage and birth value of each scalar field. The payload itself (a
// KindCodec per scalar kind) is test/fsharp/Scaffold/T01.fs's.
func installScaffoldT01(r *Registry) {
	r.TableField(TScalar, TableFieldCodec{
		Type: func(g *Gen, f *ir.Field) string {
			switch f.Type.Kind {
			case ir.TBool:
				return "bool"
			case ir.TBits:
				return scaffoldIntFSharp(false, f.Type.Width)
			default:
				return scaffoldIntFSharp(f.Type.Signed, f.Type.Width)
			}
		},
		Init: func(g *Gen, f *ir.Field) string {
			switch f.Type.Kind {
			case ir.TBool:
				return "false"
			case ir.TBits:
				return scaffoldIntLit(false, f.Type.Width, 0)
			default:
				return scaffoldIntLit(f.Type.Signed, f.Type.Width, 0)
			}
		},
	})
}

// scaffoldFor is the scaffold a slot's gate stands on: its --scaffold selection
// and the registry codec it installs. A slot's twin types use the slot's own
// construct and, for the slots whose construct nests a scalar, the surface's
// scalar scaffold — p02 for the packet arrays/structs/unions (p07, p08), t01
// for every table slot after t01. A slot that carries the scalars itself (p02,
// t01) and every fixed slot stand on no scaffold.
func scaffoldFor(id, surface string) (selection string, install func(*Registry)) {
	switch surface {
	case "packet":
		if id == "p07-packet-arrays" || id == "p08-packet-structs-unions" {
			return "p02", installScaffoldP02
		}
	case "table":
		if id != "t01-table-scalars" {
			return "t01", installScaffoldT01
		}
	}
	return "", func(*Registry) {}
}
