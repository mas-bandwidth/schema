package haxe

import (
	"fmt"
	"strings"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// THE PACKET WALK (docs/PACKET-WIRE-ALGORITHM.md §2, §3). The foundation
// owns the shape of every packet type's codec and nothing of its content:
// each type's class gets
//
//	MaxBits, MaxBytes          (§4; the write buffer is sized from MaxBytes)
//	write(w, v):Bool           the body at w's cursor (a nested type's too)
//	read(r, v):Bool            the body from r's cursor; never ENDs
//	writePacket(v):Null<Bytes> one packet: write, flush, the bytes (null on a broken writer contract)
//	readPacket(r, v):Bool      one packet: read, then END once (§3)
//
// and the statements inside write and read are the slots': each field value
// is its owning slot's PacketCodec (PacketFieldSlot), an array is p07's
// PacketArrayCodec around the element's codec, and every other item is
// p08's PacketItemCodec.

func emitPacketCodec(g *Gen, m *Module, st *ir.Struct) error {
	bits := ir.MaxBitsStruct(st)
	if bits > 1<<31-1 {
		return fmt.Errorf("haxe: type %s: MaxBits %d does not fit a Haxe Int", st.Name, bits)
	}
	w, err := packetBody(g, st, st.Items, "v", "\t\t", true)
	if err != nil {
		return err
	}
	r, err := packetBody(g, st, st.Items, "v", "\t\t", false)
	if err != nil {
		return err
	}
	m.Printf("\n\tpublic static inline final MaxBits:Int = %d;\n", bits)
	m.Printf("\tpublic static inline final MaxBytes:Int = %d;\n\n", ir.MaxBytes(bits))
	m.Printf("\t// write writes v at w's cursor; false when v breaks a writer contract (SPEC §5.1).\n")
	m.Printf("\tpublic static function write(w:WriteStream, v:%s):Bool {\n%s\t\treturn true;\n\t}\n\n", st.Name, w)
	m.Printf("\t// read reads v from r's cursor; false on a refusal (r.reason says which). It never ENDs.\n")
	m.Printf("\tpublic static function read(r:ReadStream, v:%s):Bool {\n%s\t\treturn r.ok();\n\t}\n\n", st.Name, r)
	m.Printf("\t// writePacket is one packet: the bytes, or null when v breaks a writer contract.\n")
	m.Printf("\tpublic static function writePacket(v:%s):Null<Bytes> {\n", st.Name)
	m.Printf("\t\tvar w = WriteStream.alloc(MaxBytes);\n\t\tif (!write(w, v))\n\t\t\treturn null;\n\t\treturn w.bytes();\n\t}\n\n")
	m.Printf("\t// readPacket reads one whole packet into v and ENDs it (§3); false on a refusal.\n")
	m.Printf("\tpublic static function readPacket(r:ReadStream, v:%s):Bool {\n", st.Name)
	m.Printf("\t\treturn read(r, v) && r.end();\n\t}\n")
	return nil
}

// packetBody is the statements of items, write or read.
func packetBody(g *Gen, st *ir.Struct, items []ir.Item, owner, ind string, write bool) (string, error) {
	var b strings.Builder
	body := func(items []ir.Item, ind string) (string, error) {
		return packetBody(g, st, items, owner, ind, write)
	}
	for _, it := range items {
		var s string
		var err error
		switch it := it.(type) {
		case *ir.FieldItem:
			s, err = packetField(g, it.F, owner, ind, write)
		default:
			if g.items == nil {
				return "", fmt.Errorf("haxe: type %s: p08-packet-structs-unions installed no item codec", st.Name)
			}
			if write {
				s, err = g.items.Write(st, it, owner, ind, body)
			} else {
				s, err = g.items.Read(st, it, owner, ind, body)
			}
		}
		if err != nil {
			return "", err
		}
		b.WriteString(s)
	}
	return b.String(), nil
}

func packetField(g *Gen, f *ir.Field, owner, ind string, write bool) (string, error) {
	slot := PacketFieldSlot(f)
	c, ok := g.packet[slot]
	if !ok {
		return "", fmt.Errorf("haxe: field %s: %s installed no packet codec", f.Name, slot)
	}
	codec := c.Read
	if write {
		codec = c.Write
	}
	if f.Array == ir.ArrayNone {
		return codec(FieldValue(f, owner), ind)
	}
	if g.array == nil {
		return "", fmt.Errorf("haxe: field %s: p07-packet-arrays installed no array codec", f.Name)
	}
	if write {
		return g.array.Write(f, owner, ind, ElemFunc(codec))
	}
	return g.array.Read(f, owner, ind, ElemFunc(codec))
}
