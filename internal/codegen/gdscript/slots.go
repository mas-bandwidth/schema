package gdscript

import (
	"fmt"
	"strings"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// THE SLOTS (docs/PORT-GDSCRIPT.md). The port is finished in 36 slots, the
// same IDs in every language the fleet ports. Each slot owns exactly three
// files, pre-wired here at the foundation:
//
//	internal/codegen/gdscript/slot_<slot>.go         its Carrier (codegen)
//	internal/codegen/gdscript/runtime/slot_<slot>.gd its runtime, in the
//	                                                 dispatch table
//	                                                 runtime/schema_slots.gd
//	internal/codegen/gdscript/slot_<slot>_test.go    TestSlot_GDScript_<Slot>
//	                                                 and its NegativeControl
//
// At the foundation every slot function answers errUnported and every slot
// runtime answers Refused("unimplemented: <slot>"). A card replaces one
// slot's three files and nothing else; the tables below route to them and
// are never edited by a card.

// Carrier is what one slot carries. Every member is optional.
type Carrier struct {
	// Codecs are the packet field codecs, by construct key ([FieldKey],
	// [ArrayKey]).
	Codecs map[string]FieldCodec
	// Decl emits a packet declaration the slot owns (const, enum, flags,
	// union); it is called for every declaration and ignores the others.
	Decl func(m *Module, d ir.Decl)
	// File is called once at the end of each packet module.
	File func(m *Module)
	// Table are the table field shapes, by construct key ([TableFieldKeys]).
	Table map[string]TableCodec
	// TableFile is called once at the end of the unit's table module: the
	// place a form, a text form or a view emits its API.
	TableFile func(m *Module)
}

// errUnported is a slot that has not landed.
func errUnported(slot string) error {
	return fmt.Errorf("unimplemented: %s (docs/PORT-GDSCRIPT.md, THE SLOTS)", slot)
}

// Slots is every slot, in its canonical order, and the function that answers
// its Carrier.
var Slots = []struct {
	ID    string
	Carry func() (*Carrier, error)
}{
	{"p01-const-enum-flags", slotP01ConstEnumFlags},
	{"p02-int-bits", slotP02IntBits},
	{"p03-ranged-int", slotP03RangedInt},
	{"p04-floats-compressed", slotP04FloatsCompressed},
	{"p05-int128-fixed", slotP05Int128Fixed},
	{"p06-strings-bytes", slotP06StringsBytes},
	{"p07-packet-arrays", slotP07PacketArrays},
	{"p08-packet-structs-unions", slotP08PacketStructsUnions},
	{"t01-table-scalars", slotT01TableScalars},
	{"t02-table-floats", slotT02TableFloats},
	{"t03-table-int128-fixed", slotT03TableInt128Fixed},
	{"t04-table-strings-bytes", slotT04TableStringsBytes},
	{"t05-table-blobs", slotT05TableBlobs},
	{"t06-table-by-value-pointers", slotT06TableByValuePointers},
	{"t07-table-fixed-counted-arrays", slotT07TableFixedCountedArrays},
	{"t08-table-unbounded-lists", slotT08TableUnboundedLists},
	{"t09-table-pointer-lists", slotT09TablePointerLists},
	{"t10-table-keyed-arrays", slotT10TableKeyedArrays},
	{"t11-table-maps", slotT11TableMaps},
	{"t12-table-optionals", slotT12TableOptionals},
	{"t13-table-unions-table-arms", slotT13TableUnionsTableArms},
	{"t14-table-unions-any-arm", slotT14TableUnionsAnyArm},
	{"t15-table-packet-types", slotT15TablePacketTypes},
	{"t16-table-64bit-id-vocab", slotT16Table64bitIdVocab},
	{"t17-table-defaults-renames", slotT17TableDefaultsRenames},
	{"t18-table-widening-evolution", slotT18TableWideningEvolution},
	{"t19-table-retain-unknown", slotT19TableRetainUnknown},
	{"t20-table-message-form", slotT20TableMessageForm},
	{"t21-table-json-read", slotT21TableJsonRead},
	{"t22-table-json-write", slotT22TableJsonWrite},
	{"f01-fixed-form-core", slotF01FixedFormCore},
	{"f02-fixed-form-evolution", slotF02FixedFormEvolution},
	{"f03-block-form", slotF03BlockForm},
	{"f04-cook-form", slotF04CookForm},
	{"f05-reflection-descriptors", slotF05ReflectionDescriptors},
	{"f06-cards-table", slotF06CardsTable},
}

// SlotPascal is a slot ID's PascalCase spelling, the suffix of its test:
// p03-ranged-int is P03RangedInt, so TestSlot_GDScript_P03RangedInt.
func SlotPascal(id string) string {
	var b strings.Builder
	for _, part := range strings.Split(id, "-") {
		if part == "" {
			continue
		}
		b.WriteString(strings.ToUpper(part[:1]) + part[1:])
	}
	return b.String()
}

// SlotCarrier answers a slot's Carrier, or its error.
func SlotCarrier(id string) (*Carrier, error) {
	for _, s := range Slots {
		if s.ID == id {
			return s.Carry()
		}
	}
	return nil, fmt.Errorf("gdscript: no slot %q", id)
}

// keySlot routes every construct key the foundation does not carry to the
// slot that does. Slots t18..t22 and f01..f06 carry no generation key: they
// are runtime surfaces (widening, retain-unknown, the message form, the text
// form) and forms (fixed, block, cook, the view, the cards table) whose API a
// landed slot adds through Carrier.TableFile.
var keySlot = map[string]string{
	"const":                 "p01-const-enum-flags",
	"enum":                  "p01-const-enum-flags",
	"flags":                 "p01-const-enum-flags",
	"int-signed":            "p02-int-bits",
	"bits":                  "p02-int-bits",
	"timestamp":             "p02-int-bits",
	"int-ranged":            "p03-ranged-int",
	"float32":               "p04-floats-compressed",
	"float64":               "p04-floats-compressed",
	"compressed-float":      "p04-floats-compressed",
	"int128":                "p05-int128-fixed",
	"fixed":                 "p05-int128-fixed",
	"string":                "p06-strings-bytes",
	"bytes":                 "p06-strings-bytes",
	"array-fixed":           "p07-packet-arrays",
	"array-counted":         "p07-packet-arrays",
	"nested-type":           "p08-packet-structs-unions",
	"union":                 "p08-packet-structs-unions",
	"table:scalar":          "t01-table-scalars",
	"table:float":           "t02-table-floats",
	"table:wide":            "t03-table-int128-fixed",
	"table:text":            "t04-table-strings-bytes",
	"table:blob":            "t05-table-blobs",
	"table:table-by-value":  "t06-table-by-value-pointers",
	"table:pointer":         "t06-table-by-value-pointers",
	"table:array":           "t07-table-fixed-counted-arrays",
	"table:list":            "t08-table-unbounded-lists",
	"table:unbounded-text":  "t08-table-unbounded-lists",
	"table:pointer-list":    "t09-table-pointer-lists",
	"table:keyed-array":     "t10-table-keyed-arrays",
	"table:map":             "t11-table-maps",
	"table:optional":        "t12-table-optionals",
	"table:union-table-arm": "t13-table-unions-table-arms",
	"table:union-any-arm":   "t14-table-unions-any-arm",
	"table:packet-type":     "t15-table-packet-types",
	"table:integrity":       "t16-table-64bit-id-vocab",
	"table:rename":          "t17-table-defaults-renames",
	"table:default":         "t17-table-defaults-renames",
	"table:required":        "t17-table-defaults-renames",
}

// SlotOfKey names the slot that carries a construct key, "foundation" for
// the foundation's own.
func SlotOfKey(key string) string {
	switch key {
	case KeyType, KeyTable, KeyBool, KeyUint, "table:" + KeyBool, "table:" + KeyUint:
		return "foundation"
	}
	return keySlot[key]
}

// carrierFor answers the Carrier of a construct key.
func carrierFor(key string) (*Carrier, error) {
	slot := SlotOfKey(key)
	switch slot {
	case "foundation":
		return foundation, nil
	case "":
		return nil, fmt.Errorf("gdscript: no slot carries %s", key)
	}
	c, err := SlotCarrier(slot)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return nil, fmt.Errorf("gdscript: slot %s answered no carrier", slot)
	}
	return c, nil
}

// foundation is the foundation's own Carrier: bool and the bare unsigned
// integers on both wires (codec.go, table.go).
var foundation = &Carrier{Codecs: map[string]FieldCodec{}, Table: map[string]TableCodec{}}
