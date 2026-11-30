package fsharp

// THE 36 SLOTS (docs/PORT-FSHARP.md, THE CARD MAP), the same IDs in every language of
// the wave. Each is pre-wired here and in runtime/SchemaDispatch.fs: its install is
// defined in slot_<slot>.go and answers errUnported until its card lands, which
// replaces that function's body — and edits no other file.

// Slot is one slot: its ID, its surface, what it carries, and its install.
type Slot struct {
	ID      string
	Surface string // packet, table or fixed
	Carries string
	Install func(r *Registry) error
}

// Slots is every slot, in slot order.
var Slots = []Slot{
	{"p01-const-enum-flags", "packet", "const declarations, enums and flags: the enum and flags types, a const item on the wire", installP01ConstEnumFlags},
	{"p02-int-bits", "packet", "bits(N), bool, the unranged integers and reserved(N)", installP02IntBits},
	{"p03-ranged-int", "packet", "the ranged integer: value - min in bits_required(min, max) bits", installP03RangedInt},
	{"p04-floats-compressed", "packet", "float32 and float64 (bit exact, finite only) and the compressed float", installP04FloatsCompressed},
	{"p05-int128-fixed", "packet", "int128 and uint128, and fixed(I, F) / ufixed(I, F)", installP05Int128Fixed},
	{"p06-strings-bytes", "packet", "string(N) (strict UTF-8) and bytes(N)", installP06StringsBytes},
	{"p07-packet-arrays", "packet", "fixed arrays [N]T and counted arrays [Min..N]T", installP07PacketArrays},
	{"p08-packet-structs-unions", "packet", "a nested type, a union, an if branch and align", installP08PacketStructsUnions},
	{"t01-table-scalars", "table", "bool, the integers up to 64 bits, enums, flags and timestamps on the variable wire", installT01TableScalars},
	{"t02-table-floats", "table", "float32 and float64 on the variable wire (finite only)", installT02TableFloats},
	{"t03-table-int128-fixed", "table", "int128, uint128 and fixed/ufixed on the variable wire", installT03TableInt128Fixed},
	{"t04-table-strings-bytes", "table", "string(N) and bytes(N) on the variable wire", installT04TableStringsBytes},
	{"t05-table-blobs", "table", "the byte buffers *bytes and *string", installT05TableBlobs},
	{"t06-table-by-value-pointers", "table", "a nested table by value (kind 13) and a pointer (kind 17, the node table)", installT06TableByValuePointers},
	{"t07-table-fixed-counted-arrays", "table", "[N]T and [Min..N]T arrays (kind 14)", installT07TableFixedCountedArrays},
	{"t08-table-unbounded-lists", "table", "unbounded []T lists and text lists", installT08TableUnboundedLists},
	{"t09-table-pointer-lists", "table", "lists of pointers []*T", installT09TablePointerLists},
	{"t10-table-keyed-arrays", "table", "enum-keyed arrays [E]T (kind 16)", installT10TableKeyedArrays},
	{"t11-table-maps", "table", "map[K]V", installT11TableMaps},
	{"t12-table-optionals", "table", "optional ?T fields and their presence", installT12TableOptionals},
	{"t13-table-unions-table-arms", "table", "a union with table arms (kind 15)", installT13TableUnionsTableArms},
	{"t14-table-unions-any-arm", "table", "a union whose arms are any field line", installT14TableUnionsAnyArm},
	{"t15-table-packet-types", "table", "a packet type held in a table", installT15TablePacketTypes},
	{"t16-table-64bit-id-vocab", "table", "the 64-bit id table and vocabulary rules (first use, distinctness, the 4096 bound, id capacity)", installT16Table64bitIdVocab},
	{"t17-table-defaults-renames", "table", "field defaults, elision at birth, was renames", installT17TableDefaultsRenames},
	{"t18-table-widening-evolution", "table", "the one widening rule and variable-form evolution", installT18TableWideningEvolution},
	{"t19-table-retain-unknown", "table", "retain-unknown: load, keep, and save back what this build cannot name", installT19TableRetainUnknown},
	{"t20-table-message-form", "table", "the message form (form byte 2): announcement and batches", installT20TableMessageForm},
	{"t21-table-json-read", "table", "the JSON text form, read", installT21TableJsonRead},
	{"t22-table-json-write", "table", "the JSON text form, write", installT22TableJsonWrite},
	{"f01-fixed-form-core", "fixed", "the fixed form (form byte 3): layout, record, load and save", installF01FixedFormCore},
	{"f02-fixed-form-evolution", "fixed", "the fixed form's lineage: older layouts from schema.lock", installF02FixedFormEvolution},
	{"f03-block-form", "fixed", "the block accelerator (SCHMABLK)", installF03BlockForm},
	{"f04-cook-form", "fixed", "the cooked form (SCHMCOOK)", installF04CookForm},
	{"f05-reflection-descriptors", "fixed", "the reflection descriptors (SPEC-TABLES §8)", installF05ReflectionDescriptors},
	{"f06-cards-table", "fixed", "the card record (tables/cards, docs/CARDS.md)", installF06CardsTable},
}

// BuildRegistry installs the slots keep selects (every slot when keep is nil) and
// records each install that answered errUnported. An install that fails any other
// way is a defect in that slot and panics, naming it.
func BuildRegistry(keep func(id string) bool) *Registry {
	r := NewRegistry()
	for _, s := range Slots {
		if keep != nil && !keep(s.ID) {
			continue
		}
		if err := s.Install(r); err != nil {
			if !IsUnported(err) {
				panic("fsharp: slot " + s.ID + ": " + err.Error())
			}
			r.unported = append(r.unported, s.ID)
		}
	}
	return r
}

var installed = BuildRegistry(nil)

// Installed is the registry every slot's install built: what Generate emits through.
func Installed() *Registry { return installed }

// SlotByID is the slot of that ID.
func SlotByID(id string) (Slot, bool) {
	for _, s := range Slots {
		if s.ID == id {
			return s, true
		}
	}
	return Slot{}, false
}
