package fsharp

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// THE NAMES (docs/PORT-FSHARP.md, THE TYPE MAPPING). A declaration keeps its schema
// spelling; a field is ir.GoExportName's PascalCase, the C# leg's spelling, so the
// checker's collision claims already cover F#; a package is its PascalCase namespace.
// F# quotes ANY identifier as ``name``, so a keyword costs a pair of backticks and
// never a refusal: F#'s row in the one reserved-word table (internal/check) is empty.

// fsharpKeywords is every F# keyword and reserved-for-future word (F# language
// reference, "Keyword Reference"), which the emitter quotes.
var fsharpKeywords = map[string]bool{}

func init() {
	for w := range strings.FieldsSeq(`abstract and as assert base begin class default delegate do done downcast
		downto elif else end exception extern false finally fixed for fun function global if in
		inherit inline interface internal lazy let match member module mutable namespace new not
		null of open or override private public rec return select sig static struct then to true
		try type upcast use val void when while with yield const break checked component
		constraint continue event external include mixin parallel process protected pure sealed
		tailcall trait virtual asr land lor lsl lsr lxor mod`) {
		fsharpKeywords[w] = true
	}
}

// Ident quotes s when F# reserves it.
func Ident(s string) string {
	if fsharpKeywords[s] {
		return "``" + s + "``"
	}
	return s
}

// Namespace is a package's F# namespace: example -> Example.
func Namespace(pkg string) string { return Ident(ir.GoExportName(pkg)) }

// TypeName is a declaration's F# type name.
func (g *Gen) TypeName(name string) string { return Ident(name) }

// Member is a field's F# member name: max_speed -> MaxSpeed.
func (g *Gen) Member(field string) string { return Ident(ir.GoExportName(field)) }

// DeclName is a declaration's schema name.
func DeclName(d ir.Decl) string {
	switch d := d.(type) {
	case *ir.Const:
		return d.Name
	case *ir.Enum:
		return d.Name
	case *ir.Flags:
		return d.Name
	case *ir.Struct:
		return d.Name
	case *ir.Union:
		return d.Name
	}
	return ""
}

// shellMembers are the members every generated type carries; a field whose F#
// member would take one of these names is refused by name.
var shellMembers = []string{"MaxBytes", "Write", "Read", "Encode", "Decode", "Descriptor", "Load", "Save"}

// CheckNames refuses, by name, a unit whose F# spelling would collide: a field
// member that takes a shell member's name, a declaration named as the protocol module,
// and two schema files whose output names fold to one on a case-insensitive disk.
func CheckNames(u *ir.Unit) error {
	var errs []string
	check := func(owner string, fields []*ir.Field) {
		for _, f := range fields {
			if slices.Contains(shellMembers, ir.GoExportName(f.Name)) {
				errs = append(errs, fmt.Sprintf("%s.%s: its F# member %s is the name of the member every generated type carries; rename the field", owner, f.Name, ir.GoExportName(f.Name)))
			}
		}
	}
	for _, f := range u.Files {
		for _, d := range f.Decls {
			if DeclName(d) == ProtocolModule {
				errs = append(errs, fmt.Sprintf("%s: the name is the F# target's protocol module (%s.Id); rename the declaration", DeclName(d), ProtocolModule))
			}
			if st, ok := d.(*ir.Struct); ok {
				check(st.Name, st.Fields)
			}
		}
		for _, st := range f.Tables {
			check(st.Name, st.Fields)
		}
	}
	folded := map[string]string{}
	for _, f := range u.Files {
		k := strings.ToLower(f.Base)
		if prev, ok := folded[k]; ok {
			errs = append(errs, fmt.Sprintf("%s.schema and %s.schema emit %s.fs and %s.fs, one file on a case-insensitive disk; rename one", prev, f.Base, prev, f.Base))
		}
		folded[k] = f.Base
		if strings.HasPrefix(f.Base, "_") {
			errs = append(errs, fmt.Sprintf("%s.schema: a schema file starting with _ would take the name of a file the F# target emits (%s); rename it", f.Base, ProtocolFile))
		}
	}
	if len(errs) == 0 {
		return nil
	}
	sort.Strings(errs)
	return fmt.Errorf("fsharp: %s", strings.Join(errs, "; "))
}
