// Package rust2 emits the rust2 target (see rust2.go). This file holds the
// feature-slot registry: 36 disjoint, standalone feature slots, one pre-wired
// emitter/carrier hook per slot. Each slot_<slot>.go file defines its hook and
// it is registered here, in slots.go, so the slot surface is one place and a
// new slot adds a file plus one line.
package rust2

import (
	"errors"
	"fmt"
	"sort"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// slotHook is one slot's emitter/carrier hook: it walks a unit and either
// emits that slot's output or returns its error. A slot that has not landed
// returns errSlotUnimplemented, which [Generate] treats as a no-op, so an
// unimplemented slot never blocks an unrelated construct.
type slotHook func(u *ir.Unit) (map[string][]byte, error)

// errSlotUnimplemented marks a slot that has not landed.
var errSlotUnimplemented = errors.New("unimplemented: rust2 slot")

// slotHooks is the whole rust2 slot surface, in slot order. Each
// slot_<slot>.go file defines its hook function and it is wired here, in
// slots.go.
var slotHooks = map[string]slotHook{
	"p01-const-enum-flags":           slotP01ConstEnumFlags,
	"p02-int-bits":                   slotP02IntBits,
	"p03-ranged-int":                 slotP03RangedInt,
	"p04-floats-compressed":          slotP04FloatsCompressed,
	"p05-int128-fixed":               slotP05Int128Fixed,
	"p06-strings-bytes":              slotP06StringsBytes,
	"p07-packet-arrays":              slotP07PacketArrays,
	"p08-packet-structs-unions":      slotP08PacketStructsUnions,
	"t01-table-scalars":              slotT01TableScalars,
	"t02-table-floats":               slotT02TableFloats,
	"t03-table-int128-fixed":         slotT03TableInt128Fixed,
	"t04-table-strings-bytes":        slotT04TableStringsBytes,
	"t05-table-blobs":                slotT05TableBlobs,
	"t06-table-by-value-pointers":    slotT06TableByValuePointers,
	"t07-table-fixed-counted-arrays": slotT07TableFixedCountedArrays,
	"t08-table-unbounded-lists":      slotT08TableUnboundedLists,
	"t09-table-pointer-lists":        slotT09TablePointerLists,
	"t10-table-keyed-arrays":         slotT10TableKeyedArrays,
	"t11-table-maps":                 slotT11TableMaps,
	"t12-table-optionals":            slotT12TableOptionals,
	"t13-table-unions-table-arms":    slotT13TableUnionsTableArms,
	"t14-table-unions-any-arm":       slotT14TableUnionsAnyArm,
	"t15-table-packet-types":         slotT15TablePacketTypes,
	"t16-table-64bit-id-vocab":       slotT16Table64bitIdVocab,
	"t17-table-defaults-renames":     slotT17TableDefaultsRenames,
	"t18-table-widening-evolution":   slotT18TableWideningEvolution,
	"t19-table-retain-unknown":       slotT19TableRetainUnknown,
	"t20-table-message-form":         slotT20TableMessageForm,
	"t21-table-json-read":            slotT21TableJsonRead,
	"t22-table-json-write":           slotT22TableJsonWrite,
	"f01-fixed-form-core":            slotF01FixedFormCore,
	"f02-fixed-form-evolution":       slotF02FixedFormEvolution,
	"f03-block-form":                 slotF03BlockForm,
	"f04-cook-form":                  slotF04CookForm,
	"f05-reflection-descriptors":     slotF05ReflectionDescriptors,
	"f06-cards-table":                slotF06CardsTable,
}

// SlotNames returns the rust2 slot names in lexical order.
func SlotNames() []string {
	names := make([]string, 0, len(slotHooks))
	for name := range slotHooks {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// slotUnimplemented is the base answer of a slot that has not landed: it names
// the slot so a direct request fails cleanly, while [Generate] skips it.
func slotUnimplemented(name string) (map[string][]byte, error) {
	return nil, fmt.Errorf("unimplemented: rust2-%s: %w", name, errSlotUnimplemented)
}
