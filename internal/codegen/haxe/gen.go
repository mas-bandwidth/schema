package haxe

import (
	"fmt"
	"sort"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// Gen is one generation: what every slot hook works through. A hook installs
// its codecs and adds members, declarations and files; the foundation then
// emits every module, calling the installed codecs where the walk meets a
// construct the slot owns. A hook never writes a module directly.
type Gen struct {
	Unit    *ir.Unit
	Lineage map[string][]FixedLineageEntry // the lock's fixed-form lineage, nil when no lock (f02)

	packet       map[string]PacketCodec
	array        *PacketArrayCodec
	items        *PacketItemCodec
	tableStorage map[string]TableStorage
	tableFacts   map[string]TableFacts
	members      map[string][]string
	decls        map[string][]string
	files        map[string][]byte
}

// FixedLineageEntry is one row of the lock's fixed-form lineage
// (docs/FIXED-FORM-ALGORITHM.md §5.9), handed down by compiler/target_haxe.go
// as data so this package opens no file.
type FixedLineageEntry struct {
	Wire    int
	Layout  string
	Record  string
	Retired bool
	Reason  string
	Writer  string
}

// PacketValue is one packet value a codec reads or writes: the field it
// belongs to, the lvalue of the value (v.Hp, v.Samples[i]) and, for a
// string(N) or bytes(N) value, the lvalue of its used length ("" otherwise).
type PacketValue struct {
	Field  *ir.Field
	Value  string
	Length string
}

// PacketCodec is a slot's share of a packet type's write and read bodies,
// for one VALUE of a field it owns (one element, when the field is an
// array: p07 loops and calls the element's codec).
//
// Write returns Haxe statements that write pv to the WriteStream `w`; a
// statement that finds the value outside its writer contract (SPEC §5.1)
// does `return false;` before any primitive could throw. Read returns
// statements that read one value from the ReadStream `r` into pv, testing
// `r.ok()` and doing `return false;` on a refusal BEFORE it assigns, so a
// refused read leaves the destination unwritten. `ind` is the indent.
type PacketCodec struct {
	Write func(pv PacketValue, ind string) (string, error)
	Read  func(pv PacketValue, ind string) (string, error)
}

// ElemFunc emits one element's statements: the element codec of the
// array's element slot.
type ElemFunc func(pv PacketValue, ind string) (string, error)

// PacketArrayCodec is p07's: the statements for a whole array field of the
// value `owner` (always "v"), calling elem for each element value
// ([ElemValue] spells it).
type PacketArrayCodec struct {
	Write func(f *ir.Field, owner, ind string, elem ElemFunc) (string, error)
	Read  func(f *ir.Field, owner, ind string, elem ElemFunc) (string, error)
}

// BodyFunc emits the statements of a list of items (a branch's side).
type BodyFunc func(items []ir.Item, ind string) (string, error)

// PacketItemCodec is p08's: the statements of a body item that is not a
// field — a Branch, ConstItem, ReservedItem or AlignItem — of type st, whose
// value is `owner`. body emits a branch's sides.
type PacketItemCodec struct {
	Write func(st *ir.Struct, it ir.Item, owner, ind string, body BodyFunc) (string, error)
	Read  func(st *ir.Struct, it ir.Item, owner, ind string, body BodyFunc) (string, error)
}

// TableStorage answers the member a TABLE field the foundation does not
// store is held in (a pointer, a blob, a list, a map, an optional, a
// table-closure union): its Haxe type and the constructor expression of its
// birth value.
type TableStorage func(t *ir.Struct, f *ir.Field) (typ, init string, err error)

// TableFacts answers extra facts for a table field's descriptor, as Haxe
// object-literal fields ("lo: 0, hi: 9"); they land in the descriptor's
// `facts` object, where the slot's runtime reads them.
type TableFacts func(t *ir.Struct, f *ir.Field) (string, error)

func newGen(u *ir.Unit, lineage map[string][]FixedLineageEntry) *Gen {
	return &Gen{
		Unit:         u,
		Lineage:      lineage,
		packet:       map[string]PacketCodec{},
		tableStorage: map[string]TableStorage{},
		tableFacts:   map[string]TableFacts{},
		members:      map[string][]string{},
		decls:        map[string][]string{},
		files:        map[string][]byte{},
	}
}

// PacketField installs a slot's codec for the packet values it owns.
func (g *Gen) PacketField(slot string, c PacketCodec) { g.packet[slot] = c }

// PacketArray installs p07's array codec.
func (g *Gen) PacketArray(c PacketArrayCodec) { g.array = &c }

// PacketItems installs p08's item codec.
func (g *Gen) PacketItems(c PacketItemCodec) { g.items = &c }

// TableStorageFor installs a slot's storage for the table fields it owns.
func (g *Gen) TableStorageFor(slot string, s TableStorage) { g.tableStorage[slot] = s }

// TableFactsFor installs a slot's extra descriptor facts for its table fields.
func (g *Gen) TableFactsFor(slot string, f TableFacts) { g.tableFacts[slot] = f }

// Member adds text (whole member declarations, tab-indented) inside the class
// of the named type, union or table.
func (g *Gen) Member(class, text string) { g.members[class] = append(g.members[class], text) }

// ModuleDecl adds module-level text to the module of the schema file base.
func (g *Gen) ModuleDecl(base, text string) { g.decls[base] = append(g.decls[base], text) }

// File adds a whole output file (a slash path under the output directory).
func (g *Gen) File(name string, data []byte) { g.files[name] = data }

// ModuleOf is the schema file base whose module holds a declaration.
func (g *Gen) ModuleOf(name string) string {
	if b, ok := g.Unit.DeclFile[name]; ok {
		return b
	}
	for _, f := range g.Unit.Files {
		for _, t := range f.Tables {
			if t.Name == name {
				return f.Base
			}
		}
		for _, un := range f.TableUnions {
			if un.Name == name {
				return f.Base
			}
		}
	}
	return g.Unit.Files[0].Base
}

// ElemValue is the PacketValue of element `index` of the array field f of
// owner: owner.<Member>[index], its length owner.<Member>Lengths[index] for a
// string(N) or bytes(N) element.
func ElemValue(f *ir.Field, owner, index string) PacketValue {
	pv := PacketValue{Field: f, Value: fmt.Sprintf("%s.%s[%s]", owner, MemberName(f), index)}
	if f.Type.Kind == ir.TString || f.Type.Kind == ir.TBytes {
		pv.Length = fmt.Sprintf("%s.%sLengths[%s]", owner, MemberName(f), index)
	}
	return pv
}

// FieldValue is the PacketValue of a field that is not an array.
func FieldValue(f *ir.Field, owner string) PacketValue {
	pv := PacketValue{Field: f, Value: owner + "." + MemberName(f)}
	if f.Type.Kind == ir.TString || f.Type.Kind == ir.TBytes {
		pv.Length = owner + "." + MemberName(f) + "Length"
	}
	return pv
}

// runSlots calls every hook slotTable lists, construct slots only when the
// unit uses them. absent collects the surface slots that answered
// unimplemented.
func (g *Gen) runSlots() (absent []string, err error) {
	used := classify(g.Unit)
	for _, s := range slotTable {
		switch s.Kind {
		case construct:
			why, ok := used[s.ID]
			if !ok {
				continue
			}
			if herr := s.Hook(g); herr != nil {
				return nil, fmt.Errorf("%w; the unit uses it at %s", herr, why)
			}
		case surface:
			if herr := s.Hook(g); herr != nil {
				if !IsUnported(herr) {
					return nil, herr
				}
				absent = append(absent, s.ID)
			}
		}
	}
	sort.Strings(absent)
	return absent, nil
}
