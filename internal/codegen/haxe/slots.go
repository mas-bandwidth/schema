package haxe

import (
	"errors"
	"fmt"
	"strings"
)

// THE SLOTS (docs/PORT-HAXE.md, THE CARDS). The Haxe port is finished by 36
// cards, one per slot, with the same slot ids in every language of the wave.
// Each slot owns exactly its own files and edits nothing shared:
//
//	internal/codegen/haxe/slot_<id>.go          its Go hook (slotTable below)
//	internal/codegen/haxe/runtime/slot_<id>.hx  its Haxe runtime class, emitted as schemahx/Slot<Pascal>.hx
//	internal/codegen/haxe/slot_<id>_test.go     TestSlot_Haxe_<Pascal> and ...NegativeControl
//	compiler/carries_haxe_<id>.go               where the card lifts a compiler carry gate
//
// All four exist at the foundation as stubs, already wired: slotTable calls
// every hook, runtime/schemahx/Slots.hx dispatches to every runtime class,
// and every stub answers "unimplemented: <id>".

// errUnportedBase is what every stub returns, wrapped with the slot's id.
var errUnportedBase = errors.New("unimplemented")

// errUnported is a slot's refusal while its card has not landed: the unit
// uses a construct the slot owns, and the Haxe backend refuses it by name.
func errUnported(slot string) error {
	return fmt.Errorf("haxe: %w: %s (docs/PORT-HAXE.md, THE CARDS: card haxe-%s)", errUnportedBase, slot, slot)
}

// IsUnported reports whether err is a slot's "unimplemented" refusal.
func IsUnported(err error) bool { return errors.Is(err, errUnportedBase) }

// slotKind says when Generate calls a slot's hook.
type slotKind int

const (
	// construct: called when the unit uses a construct the slot owns
	// (classify.go); its refusal refuses the unit.
	construct slotKind = iota
	// surface: an optional API (a form, a text form, an accelerator), called
	// on every unit; an unimplemented answer leaves the API out and is not a
	// refusal, any other error is.
	surface
)

type slotEntry struct {
	ID   string
	Kind slotKind
	Hook func(g *Gen) error
}

// slotTable is every slot, in the order the hooks run. The order is fixed so
// the output is deterministic; no slot may depend on another's having run.
var slotTable = []slotEntry{
	{"p01-const-enum-flags", construct, slotP01ConstEnumFlags},
	{"p02-int-bits", construct, slotP02IntBits},
	{"p03-ranged-int", construct, slotP03RangedInt},
	{"p04-floats-compressed", construct, slotP04FloatsCompressed},
	{"p05-int128-fixed", construct, slotP05Int128Fixed},
	{"p06-strings-bytes", construct, slotP06StringsBytes},
	{"p07-packet-arrays", construct, slotP07PacketArrays},
	{"p08-packet-structs-unions", construct, slotP08PacketStructsUnions},
	{"t01-table-scalars", construct, slotT01TableScalars},
	{"t02-table-floats", construct, slotT02TableFloats},
	{"t03-table-int128-fixed", construct, slotT03TableInt128Fixed},
	{"t04-table-strings-bytes", construct, slotT04TableStringsBytes},
	{"t05-table-blobs", construct, slotT05TableBlobs},
	{"t06-table-by-value-pointers", construct, slotT06TableByValuePointers},
	{"t07-table-fixed-counted-arrays", construct, slotT07TableFixedCountedArrays},
	{"t08-table-unbounded-lists", construct, slotT08TableUnboundedLists},
	{"t09-table-pointer-lists", construct, slotT09TablePointerLists},
	{"t10-table-keyed-arrays", construct, slotT10TableKeyedArrays},
	{"t11-table-maps", construct, slotT11TableMaps},
	{"t12-table-optionals", construct, slotT12TableOptionals},
	{"t13-table-unions-table-arms", construct, slotT13TableUnionsTableArms},
	{"t14-table-unions-any-arm", construct, slotT14TableUnionsAnyArm},
	{"t15-table-packet-types", construct, slotT15TablePacketTypes},
	{"t16-table-64bit-id-vocab", construct, slotT16Table64bitIdVocab},
	{"t17-table-defaults-renames", construct, slotT17TableDefaultsRenames},
	{"t18-table-widening-evolution", surface, slotT18TableWideningEvolution},
	{"t19-table-retain-unknown", surface, slotT19TableRetainUnknown},
	{"t20-table-message-form", surface, slotT20TableMessageForm},
	{"t21-table-json-read", surface, slotT21TableJsonRead},
	{"t22-table-json-write", surface, slotT22TableJsonWrite},
	{"f01-fixed-form-core", construct, slotF01FixedFormCore},
	{"f02-fixed-form-evolution", construct, slotF02FixedFormEvolution},
	{"f03-block-form", surface, slotF03BlockForm},
	{"f04-cook-form", surface, slotF04CookForm},
	{"f05-reflection-descriptors", surface, slotF05ReflectionDescriptors},
	{"f06-cards-table", surface, slotF06CardsTable},
}

// SlotIDs is every slot id, in slotTable order: the index of an id here is
// the slot number the runtime's descriptors and Slots.hx dispatch on.
func SlotIDs() []string {
	out := make([]string, len(slotTable))
	for i, s := range slotTable {
		out[i] = s.ID
	}
	return out
}

// slotIndex is an id's slot number; it panics on an id no slot has, which is
// a foundation bug and never input.
func slotIndex(id string) int {
	for i, s := range slotTable {
		if s.ID == id {
			return i
		}
	}
	panic("haxe: no slot " + id)
}

// SlotPascal is a slot id's Pascal spelling: p03-ranged-int -> P03RangedInt,
// the name of its runtime class (Slot<Pascal>) and of its tests
// (TestSlot_Haxe_<Pascal>).
func SlotPascal(id string) string {
	var b strings.Builder
	for _, part := range strings.Split(id, "-") {
		if part != "" {
			b.WriteString(strings.ToUpper(part[:1]) + part[1:])
		}
	}
	return b.String()
}
