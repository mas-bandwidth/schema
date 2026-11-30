package kotlin

import (
	"fmt"
	"github.com/mas-bandwidth/schema/v3/internal/codegen/kotlin/feature"
	"github.com/mas-bandwidth/schema/v3/ir"
)

var slots = []struct {
	emit    func(*ir.Unit) (feature.Output, error)
	carries func() []string
}{
	{emitP01ConstEnumFlags, carriesP01ConstEnumFlags},
	{emitP02IntBits, carriesP02IntBits},
	{emitP03RangedInt, carriesP03RangedInt},
	{emitP04FloatsCompressed, carriesP04FloatsCompressed},
	{emitP05Int128Fixed, carriesP05Int128Fixed},
	{emitP06StringsBytes, carriesP06StringsBytes},
	{emitP07PacketArrays, carriesP07PacketArrays},
	{emitP08PacketStructsUnions, carriesP08PacketStructsUnions},
	{emitT01TableScalars, carriesT01TableScalars},
	{emitT02TableFloats, carriesT02TableFloats},
	{emitT03TableInt128Fixed, carriesT03TableInt128Fixed},
	{emitT04TableStringsBytes, carriesT04TableStringsBytes},
	{emitT05TableBlobs, carriesT05TableBlobs},
	{emitT06TableByValuePointers, carriesT06TableByValuePointers},
	{emitT07TableFixedCountedArrays, carriesT07TableFixedCountedArrays},
	{emitT08TableUnboundedLists, carriesT08TableUnboundedLists},
	{emitT09TablePointerLists, carriesT09TablePointerLists},
	{emitT10TableKeyedArrays, carriesT10TableKeyedArrays},
	{emitT11TableMaps, carriesT11TableMaps},
	{emitT12TableOptionals, carriesT12TableOptionals},
	{emitT13TableUnionsTableArms, carriesT13TableUnionsTableArms},
	{emitT14TableUnionsAnyArm, carriesT14TableUnionsAnyArm},
	{emitT15TablePacketTypes, carriesT15TablePacketTypes},
	{emitT16Table64bitIdVocab, carriesT16Table64bitIdVocab},
	{emitT17TableDefaultsRenames, carriesT17TableDefaultsRenames},
	{emitT18TableWideningEvolution, carriesT18TableWideningEvolution},
	{emitT19TableRetainUnknown, carriesT19TableRetainUnknown},
	{emitT20TableMessageForm, carriesT20TableMessageForm},
	{emitT21TableJsonRead, carriesT21TableJsonRead},
	{emitT22TableJsonWrite, carriesT22TableJsonWrite},
	{emitF01FixedFormCore, carriesF01FixedFormCore},
	{emitF02FixedFormEvolution, carriesF02FixedFormEvolution},
	{emitF03BlockForm, carriesF03BlockForm},
	{emitF04CookForm, carriesF04CookForm},
	{emitF05ReflectionDescriptors, carriesF05ReflectionDescriptors},
	{emitF06CardsTable, carriesF06CardsTable},
}

func Carries() []string {
	var keys []string
	seen := map[string]bool{}
	for _, slot := range slots {
		for _, key := range slot.carries() {
			if !seen[key] {
				seen[key] = true
				keys = append(keys, key)
			}
		}
	}
	return keys
}

func emitSlots(u *ir.Unit, out map[string][]byte) (map[ir.Decl]bool, error) {
	complete := map[ir.Decl]bool{}
	for _, slot := range slots {
		result, err := slot.emit(u)
		if err != nil {
			return nil, err
		}
		for name, source := range result.Files {
			if _, exists := out[name]; exists {
				return nil, fmt.Errorf("duplicate generated file %q", name)
			}
			out[name] = source
		}
		for _, d := range result.Complete {
			complete[d] = true
		}
	}
	return complete, nil
}
