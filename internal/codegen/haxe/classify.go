package haxe

import (
	"fmt"
	"sort"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// classify answers every CONSTRUCT slot the unit uses, each with the first
// place it is used (a diagnostic). It is the foundation's one statement of
// which slot owns what (docs/PORT-HAXE.md, THE CARDS), and every card's
// brief is written from it.
func classify(u *ir.Unit) map[string]string {
	used := map[string]string{}
	use := func(slot, where string) {
		if _, ok := used[slot]; !ok {
			used[slot] = where
		}
	}
	// the packet surface: every type and union of every file
	for _, f := range u.Files {
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ir.Union:
				use("p08-packet-structs-unions", "union "+d.Name)
			case *ir.Struct:
				classifyItems(d, d.Items, use)
			}
		}
	}
	// the table surface: every table of the closure, the generated entries
	// included, in name order
	names := make([]string, 0, len(u.Tables))
	for n := range u.Tables {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		t := u.Tables[n]
		where := "table " + t.Name
		if t.FixedDeclared {
			use("f01-fixed-form-core", where)
		}
		if t.Integrity != "" {
			use("f02-fixed-form-evolution", where+" (integrity)")
		}
		if t.WasName != "" {
			use("t17-table-defaults-renames", where+" (was)")
		}
		for _, f := range t.Fields {
			fw := fmt.Sprintf("%s.%s", t.Name, f.Name)
			if f.Required || f.WasName != "" || f.RangeOneSided {
				use("t17-table-defaults-renames", fw)
			}
			use(TableFieldSlot(f), fw)
		}
	}
	for _, un := range u.TableUnions {
		for _, v := range un.Variants {
			if v.WasName != "" {
				use("t17-table-defaults-renames", "union "+un.Name+"."+v.Name+" (was)")
			}
		}
	}
	for _, e := range u.Enums {
		for _, w := range e.Was {
			if w != "" {
				use("t17-table-defaults-renames", "enum "+e.Name+" (was)")
			}
		}
	}
	return used
}

// classifyItems walks a packet type's items.
func classifyItems(st *ir.Struct, items []ir.Item, use func(slot, where string)) {
	for _, it := range items {
		switch it := it.(type) {
		case *ir.FieldItem:
			where := st.Name + "." + it.F.Name
			if it.F.Array != ir.ArrayNone {
				use("p07-packet-arrays", where)
			}
			use(PacketFieldSlot(it.F), where)
		case *ir.Branch:
			use("p08-packet-structs-unions", st.Name+" (if "+it.Cond+")")
			classifyItems(st, it.Then, use)
			classifyItems(st, it.Else, use)
		case *ir.ConstItem:
			use("p08-packet-structs-unions", st.Name+" (const)")
		case *ir.ReservedItem:
			use("p08-packet-structs-unions", st.Name+" (reserved)")
		case *ir.AlignItem:
			use("p08-packet-structs-unions", st.Name+" (align)")
		}
	}
}

// PacketValueSlot is the slot that owns one packet VALUE of type t (one
// element of an array; p07 owns the array around it).
func PacketValueSlot(t ir.FieldType) string {
	switch t.Kind {
	case ir.TNamed:
		switch t.Ref.(type) {
		case *ir.Enum, *ir.Flags:
			return "p01-const-enum-flags"
		}
		return "p08-packet-structs-unions"
	case ir.TFloat32, ir.TFloat64:
		return "p04-floats-compressed"
	case ir.TFixed:
		return "p05-int128-fixed"
	case ir.TString, ir.TBytes:
		return "p06-strings-bytes"
	case ir.TInt:
		if t.Width > 64 {
			return "p05-int128-fixed"
		}
	}
	return "p02-int-bits" // bool, bits(N), a bare integer; a ranged one is p03's (packetFieldSlot)
}

// PacketFieldSlot is PacketValueSlot with the field's range: a ranged
// integer of 64 bits or fewer is p03's.
func PacketFieldSlot(f *ir.Field) string {
	if f.Type.Kind == ir.TInt && f.Type.Width <= 64 && f.HasIntRange {
		return "p03-ranged-int"
	}
	return PacketValueSlot(f.Type)
}

// TableFieldSlot is the slot that owns a TABLE field: its storage when the
// foundation does not store it, its descriptor facts, and its form-1 codec
// (the runtime class the descriptor's slot number dispatches to).
func TableFieldSlot(f *ir.Field) string {
	t := f.Type
	switch {
	case f.IsMap():
		if t.Optional {
			return "t12-table-optionals"
		}
		return "t11-table-maps"
	case t.Optional:
		return "t12-table-optionals"
	case f.KeyEnum != "":
		return "t10-table-keyed-arrays"
	case f.Array == ir.ArrayList:
		if t.Pointer {
			return "t09-table-pointer-lists"
		}
		return "t08-table-unbounded-lists"
	case f.Array != ir.ArrayNone:
		if t.Pointer {
			return "t09-table-pointer-lists"
		}
		if t.TextUnbounded() {
			return "t08-table-unbounded-lists"
		}
		return "t07-table-fixed-counted-arrays"
	case t.Pointer && (t.Kind == ir.TBytes || t.Kind == ir.TString):
		return "t05-table-blobs"
	case t.Pointer:
		return "t06-table-by-value-pointers"
	case t.TextUnbounded():
		return "t08-table-unbounded-lists"
	}
	switch t.Kind {
	case ir.TNamed:
		switch r := t.Ref.(type) {
		case *ir.Enum:
			return "t16-table-64bit-id-vocab"
		case *ir.Flags:
			return "t01-table-scalars"
		case *ir.Union:
			if !r.TableClosureOnly() && !r.HasTableArm() {
				return "t15-table-packet-types"
			}
			for _, v := range r.Variants {
				if v.F != nil && !(v.Ref != nil && v.Ref.IsTable && v.F.Array == ir.ArrayNone) {
					return "t14-table-unions-any-arm"
				}
			}
			return "t13-table-unions-table-arms"
		case *ir.Struct:
			if r.IsTable {
				return "t06-table-by-value-pointers"
			}
			return "t15-table-packet-types"
		}
	case ir.TFloat32, ir.TFloat64:
		return "t02-table-floats"
	case ir.TFixed:
		return "t03-table-int128-fixed"
	case ir.TString, ir.TBytes:
		return "t04-table-strings-bytes"
	case ir.TInt:
		if t.Timestamp || t.Width > 64 {
			return "t03-table-int128-fixed"
		}
	}
	return "t01-table-scalars" // bool, intN/uintN to 64 bits, bits(N), flags
}

// foundationStores reports whether the foundation emits a table field's
// storage itself (the type surface's mapping); every other field's member is
// its slot's TableStorage.
func foundationStores(f *ir.Field) bool {
	t := f.Type
	if f.IsMap() || t.Optional || t.Pointer || f.Array == ir.ArrayList || t.TextUnbounded() {
		return false
	}
	if t.Kind == ir.TNamed {
		if un, ok := t.Ref.(*ir.Union); ok && (un.TableClosureOnly() || un.HasTableArm()) {
			return false
		}
	}
	return true
}
