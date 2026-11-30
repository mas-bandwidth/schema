//go:build schema_leg_js2

package js2

// ErrSlotUnimplemented is the refusal a pre-wired slot hook returns at base: the
// slot is registered and named, but its emitter/carrier has not landed. A
// construct that reaches the slot refuses loudly by name, without blocking
// constructs other slots already emit.
type ErrSlotUnimplemented struct{ Slot string }

func (e *ErrSlotUnimplemented) Error() string {
	return "js2: slot " + e.Slot + " is unimplemented at this base"
}

// slotHook is one feature slot's pre-wired emitter/carrier hook, named by its
// kebab-case slot. Unimplemented returns the base refusal for the slot.
type slotHook string

func (s slotHook) Unimplemented() error {
	return &ErrSlotUnimplemented{Slot: string(s)}
}

// slots is the registration of every feature slot, in port order. Each entry
// lives in its own slot_<slot>.go file, so a slot is one file and a new one
// adds a file.
var slots = []slotHook{
	slotP01ConstEnumFlags,
	slotP02IntBits,
	slotP03RangedInt,
	slotP04FloatsCompressed,
	slotP05Int128Fixed,
	slotP06StringsBytes,
	slotP07PacketArrays,
	slotP08PacketStructsUnions,
	slotT01TableScalars,
	slotT02TableFloats,
	slotT03TableInt128Fixed,
	slotT04TableStringsBytes,
	slotT05TableBlobs,
	slotT06TableByValuePointers,
	slotT07TableFixedCountedArrays,
	slotT08TableUnboundedLists,
	slotT09TablePointerLists,
	slotT10TableKeyedArrays,
	slotT11TableMaps,
	slotT12TableOptionals,
	slotT13TableUnionsTableArms,
	slotT14TableUnionsAnyArm,
	slotT15TablePacketTypes,
	slotT16Table64BitIdVocab,
	slotT17TableDefaultsRenames,
	slotT18TableWideningEvolution,
	slotT19TableRetainUnknown,
	slotT20TableMessageForm,
	slotT21TableJsonRead,
	slotT22TableJsonWrite,
	slotF01FixedFormCore,
	slotF02FixedFormEvolution,
	slotF03BlockForm,
	slotF04CookForm,
	slotF05ReflectionDescriptors,
	slotF06CardsTable,
}

// slotRefusal returns the base refusal for a kebab-case slot name.
func slotRefusal(name string) error {
	for _, s := range slots {
		if string(s) == name {
			return s.Unimplemented()
		}
	}
	return &ErrSlotUnimplemented{Slot: name}
}
