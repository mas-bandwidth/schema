// Package fsharp emits the F# target (docs/PORT-FSHARP.md): one .fs file per schema
// file — Wire.schema -> Wire.fs — deterministic to the byte (SPEC §6.1), the runtime
// in runtime/, and CompileOrder.props, the order F# must compile them in.
//
// THIS PACKAGE IS THE FOUNDATION, AND THE FOUNDATION CARRIES NO CONSTRUCT. It owns the
// walk, the SHELLS (the sealed class a `type` becomes — its MaxBytes, Write, Read,
// Encode and Decode — and the class and descriptor a `table` becomes), the names, the
// file order and the runtime emission. Every wire construct — an integer, an enum, an
// array, a branch, a map — belongs to one of the 36 SLOTS (slots.go, THE CARD MAP), and
// each slot is pre-wired: slot_<slot>.go's install registers the slot's codecs into the
// Registry, runtime/slot_<slot>.fs's install fills the runtime Dispatch, and
// slot_<slot>_test.go is its gate. At base every install answers errUnported, so a
// card edits only its slot's three files and lands in any order.
//
// A declaration whose closure uses a construct no installed slot carries is REFUSED BY
// NAME in a normal generation, naming the construct and its slot. The partial
// generation (Options.Partial), which the leg's own harness builds, emits every
// declaration it can and records each one it cannot in FSharpPending.txt, so a golden
// or a corpus row runs the day its last slot lands and is PENDING, named, until then.
package fsharp

import (
	"embed"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/genheader"
	"github.com/mas-bandwidth/schema/v3/ir"
)

// runtimeFS is the F# runtime, emitted into the unit's runtime/ directory.
//
//go:embed runtime/*.fs
var runtimeFS embed.FS

// The output's fixed names.
const (
	CompileOrderFile = "CompileOrder.props"
	RuntimeDir       = "runtime"
	RuntimePropsFile = "Runtime.props"
	ProtocolFile     = "_Protocol.fs"
	PendingFile      = "FSharpPending.txt"
	// ProtocolModule is the module ProtocolFile declares (ProtocolInfo.Id,
	// ProtocolInfo.Package); a declaration of that name is refused (CheckNames).
	ProtocolModule = "ProtocolInfo"
)

// RuntimeOrder is the runtime's compile order: the two core files, every slot's file
// in slot order (each depends on the core alone), and the dispatch, which installs
// them all. The emitted Runtime.props and the runtime's own SchemaRuntime.fsproj list
// exactly this order; TestRuntimeOrderIsTheEmbeddedRuntime holds the three together.
func RuntimeOrder() []string {
	out := []string{"SchemaRuntime.fs", "SchemaTables.fs"}
	for _, s := range Slots {
		out = append(out, SlotFile(s.ID)+".fs")
	}
	return append(out, "SchemaDispatch.fs")
}

// SlotFile is a slot's file stem: slot_p03-ranged-int. The ID keeps its hyphens: an
// underscore spelling would end slot_t14_table_unions_any_arm.go in the GOARCH suffix _arm.
func SlotFile(id string) string { return "slot_" + id }

// Options selects the generation.
type Options struct {
	// Partial emits every declaration whose closure is carried and records the rest in
	// FSharpPending.txt instead of refusing. The leg's harness builds with it; a user's
	// `schema generate` never does.
	Partial bool
}

// Generate is the normal generation: every declaration, or a refusal naming the first
// construct no installed slot carries.
func Generate(u *ir.Unit) (map[string][]byte, error) {
	return GenerateWith(u, Options{})
}

// GenerateWith is Generate under opts, through the installed slots.
func GenerateWith(u *ir.Unit, opts Options) (map[string][]byte, error) {
	return GenerateRegistry(u, opts, Installed())
}

// GenerateRegistry is Generate under opts through reg: what a slot's gate uses to
// generate with exactly the slots it names.
func GenerateRegistry(u *ir.Unit, opts Options, reg *Registry) (map[string][]byte, error) {
	if err := CheckNames(u); err != nil {
		return nil, err
	}
	g := &Gen{Unit: u, Namespace: Namespace(u.Package), reg: reg, pending: map[string]string{}}
	g.plan()
	if !opts.Partial {
		if name, why, ok := g.firstPending(); ok {
			return nil, fmt.Errorf("fsharp: %s cannot be generated: %s (docs/PORT-FSHARP.md, THE CARD MAP)", name, why)
		}
	}
	order, err := FileOrder(u)
	if err != nil {
		return nil, err
	}
	out := map[string][]byte{}
	for _, f := range u.Files {
		src, err := g.file(f)
		if err != nil {
			return nil, err
		}
		out[f.Base+".fs"] = src
	}
	out[ProtocolFile] = g.protocol()
	for _, name := range RuntimeOrder() {
		data, err := runtimeFS.ReadFile("runtime/" + name)
		if err != nil {
			return nil, fmt.Errorf("fsharp: the embedded runtime has no %s", name)
		}
		out[RuntimeDir+"/"+name] = data
	}
	out[RuntimeDir+"/"+RuntimePropsFile] = runtimeProps()
	out[CompileOrderFile] = compileOrder(order)
	if opts.Partial {
		out[PendingFile] = g.pendingReport()
	}
	return out, nil
}

// runtimeProps compiles the runtime in RuntimeOrder. It sets SchemaFSharpRuntime, so a
// project that imports two units' CompileOrder.props compiles the runtime once: imports
// are read in order, and the second unit's guard sees the first's property.
func runtimeProps() []byte {
	var b strings.Builder
	b.WriteString("<Project>\n")
	b.WriteString("  <!-- Code generated by the schema compiler. DO NOT EDIT. The F# runtime in its\n")
	b.WriteString("       compile order (docs/PORT-FSHARP.md, THE RUNTIME LAYOUT). -->\n")
	b.WriteString("  <PropertyGroup>\n    <SchemaFSharpRuntime>$(MSBuildThisFileDirectory)</SchemaFSharpRuntime>\n  </PropertyGroup>\n")
	b.WriteString("  <ItemGroup>\n")
	for _, r := range RuntimeOrder() {
		fmt.Fprintf(&b, "    <Compile Include=\"$(MSBuildThisFileDirectory)%s\" />\n", r)
	}
	b.WriteString("  </ItemGroup>\n</Project>\n")
	return []byte(b.String())
}

// compileOrder is the fragment a project imports to compile the unit: the runtime
// (once per project), the protocol module, then the schema files in dependency order.
func compileOrder(files []string) []byte {
	var b strings.Builder
	b.WriteString("<Project>\n")
	b.WriteString("  <!-- Code generated by the schema compiler. DO NOT EDIT. F# compiles in this order\n")
	b.WriteString("       (docs/PORT-FSHARP.md, THE RUNTIME LAYOUT): the runtime, the protocol module, then\n")
	b.WriteString("       the schema files, each after every file it references. -->\n")
	fmt.Fprintf(&b, "  <Import Project=\"$(MSBuildThisFileDirectory)%s/%s\" Condition=\"'$(SchemaFSharpRuntime)' == ''\" />\n", RuntimeDir, RuntimePropsFile)
	b.WriteString("  <ItemGroup>\n")
	fmt.Fprintf(&b, "    <Compile Include=\"$(MSBuildThisFileDirectory)%s\" />\n", ProtocolFile)
	for _, f := range files {
		fmt.Fprintf(&b, "    <Compile Include=\"$(MSBuildThisFileDirectory)%s.fs\" />\n", f)
	}
	b.WriteString("  </ItemGroup>\n</Project>\n")
	return []byte(b.String())
}

// FileOrder is the unit's files in an order F# can compile: each after every file it
// references (ir.FileDeps), ties broken by name. A reference cycle between files has
// no such order and is refused by name: F# resolves a name only from a file compiled
// before it, and `namespace rec` reaches across one file, never two.
func FileOrder(u *ir.Unit) ([]string, error) {
	deps := ir.FileDeps(u)
	var names []string
	for _, f := range u.Files {
		names = append(names, f.Base)
	}
	sort.Strings(names)
	done := map[string]bool{}
	var out []string
	for len(out) < len(names) {
		progressed := false
		for _, n := range names {
			if done[n] {
				continue
			}
			ready := true
			for d := range deps[n] {
				if d != n && !done[d] {
					ready = false
				}
			}
			if ready {
				done[n] = true
				out = append(out, n)
				progressed = true
			}
		}
		if !progressed {
			var left []string
			for _, n := range names {
				if !done[n] {
					left = append(left, n+".schema")
				}
			}
			return nil, fmt.Errorf("fsharp: the files %s reference each other in a cycle, and F# compiles a file only after every file it references; move the declarations that close the cycle into one file (docs/PORT-FSHARP.md, THE RUNTIME LAYOUT)", strings.Join(left, ", "))
		}
	}
	return out, nil
}

// Gen is one generation: the unit, its namespace, the registry it emits through and
// the plan of what is emitted. A slot's codec receives it and calls back into it.
type Gen struct {
	Unit      *ir.Unit
	Namespace string
	reg       *Registry
	pending   map[string]string // declaration name -> why it is not emitted
}

// plan decides, once, which declarations are emitted: one is emitted when every
// construct it uses is registered and every declaration it names is emitted.
func (g *Gen) plan() {
	decls := map[string]ir.Decl{}
	tables := map[string]*ir.Struct{}
	unions := map[string]*ir.Union{}
	for _, f := range g.Unit.Files {
		for _, d := range f.Decls {
			decls[DeclName(d)] = d
		}
		for _, st := range f.Tables {
			tables[st.Name] = st
		}
		for _, un := range f.TableUnions {
			unions[un.Name] = un
		}
	}
	for changed := true; changed; {
		changed = false
		mark := func(name, why string, ok bool) {
			if ok {
				g.pending[name] = why
				changed = true
			}
		}
		for _, name := range slices.Sorted(maps.Keys(decls)) {
			if _, done := g.pending[name]; !done {
				why, ok := g.lacks(decls[name])
				mark(name, why, ok)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(tables)) {
			if _, done := g.pending[name]; !done {
				why, ok := g.lacksTable(tables[name])
				mark(name, why, ok)
			}
		}
		for _, name := range slices.Sorted(maps.Keys(unions)) {
			if _, done := g.pending[name]; !done && !g.reg.hasDecl(TUnionTableArm) {
				mark(name, "a union a table closure holds: "+missing(TUnionTableArm), true)
			}
		}
	}
}

// named reports why a field's named declaration is not emitted, if it is not.
func (g *Gen) named(owner string, f *ir.Field) (string, bool) {
	if f.Type.Kind != ir.TNamed {
		return "", false
	}
	if _, p := g.pending[f.Type.Name]; p {
		return fmt.Sprintf("%s.%s names %s, which is not generated", owner, f.Name, f.Type.Name), true
	}
	return "", false
}

// lacks names the first thing packet declaration d needs that this generation lacks.
func (g *Gen) lacks(d ir.Decl) (string, bool) {
	if c := DeclConstruct(d); c != "" && !g.reg.hasDecl(c) {
		return missing(c), true
	}
	field := func(owner string, f *ir.Field) (string, bool) {
		for _, c := range FieldConstructs(f) {
			if !g.reg.hasField(c) {
				return fmt.Sprintf("%s.%s is %s", owner, f.Name, missing(c)), true
			}
		}
		return g.named(owner, f)
	}
	switch d := d.(type) {
	case *ir.Struct:
		var walk func(items []ir.Item) (string, bool)
		walk = func(items []ir.Item) (string, bool) {
			for _, it := range items {
				switch it := it.(type) {
				case *ir.FieldItem:
					if why, bad := field(d.Name, it.F); bad {
						return why, true
					}
				case *ir.Branch:
					if !g.reg.hasItem(CBranch) {
						return fmt.Sprintf("%s has an if branch: %s", d.Name, missing(CBranch)), true
					}
					if why, bad := walk(it.Then); bad {
						return why, true
					}
					if why, bad := walk(it.Else); bad {
						return why, true
					}
				default:
					if c := ItemConstruct(it); !g.reg.hasItem(c) {
						return fmt.Sprintf("%s has %s", d.Name, missing(c)), true
					}
				}
			}
			return "", false
		}
		return walk(d.Items)
	case *ir.Union:
		for _, v := range d.Variants {
			if v.F != nil {
				if why, bad := field(d.Name, v.F); bad {
					return why, true
				}
			}
		}
	}
	return "", false
}

// lacksTable names the first thing table st needs that this generation lacks.
func (g *Gen) lacksTable(st *ir.Struct) (string, bool) {
	if st.FixedDeclared && !g.reg.tableAbout[TFixedForm] {
		return fmt.Sprintf("%s is a fixed table: %s", st.Name, missing(TFixedForm)), true
	}
	if st.WasName != "" && !g.reg.tableAbout[TDefaultsRename] {
		return fmt.Sprintf("%s renames a table: %s", st.Name, missing(TDefaultsRename)), true
	}
	for _, f := range st.Fields {
		for _, c := range TableConstructs(f) {
			ok := g.reg.hasTableField(c)
			if c == TDefaultsRename {
				ok = g.reg.tableAbout[c]
			}
			if !ok {
				return fmt.Sprintf("%s.%s is %s", st.Name, f.Name, missing(c)), true
			}
		}
		if why, bad := g.named(st.Name, f); bad {
			return why, true
		}
	}
	return "", false
}

// firstPending is the first declaration, by name, this generation cannot emit.
func (g *Gen) firstPending() (string, string, bool) {
	names := slices.Sorted(maps.Keys(g.pending))
	if len(names) == 0 {
		return "", "", false
	}
	return names[0], g.pending[names[0]], true
}

// Emitted reports whether the declaration is in this generation's output.
func (g *Gen) Emitted(name string) bool {
	_, pending := g.pending[name]
	return !pending
}

func (g *Gen) pendingReport() []byte {
	var b strings.Builder
	b.WriteString("# Code generated by the schema compiler (fsharp, partial). DO NOT EDIT.\n")
	b.WriteString("# Each declaration this generation left out, a tab, and what it lacks.\n")
	for _, name := range slices.Sorted(maps.Keys(g.pending)) {
		fmt.Fprintf(&b, "%s\t%s\n", name, g.pending[name])
	}
	return []byte(b.String())
}

func header(source string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "// Code generated by the schema compiler from %s. DO NOT EDIT.\n", source)
	b.WriteString(genheader.Line("//"))
	return b.String()
}

func (g *Gen) protocol() []byte {
	var b strings.Builder
	b.WriteString(header("the unit's schema files"))
	fmt.Fprintf(&b, "namespace %s\n\n", g.Namespace)
	b.WriteString("/// The unit's identity on the wire (SPEC §3.2).\n")
	b.WriteString("[<RequireQualifiedAccess>]\n")
	fmt.Fprintf(&b, "module %s =\n", ProtocolModule)
	fmt.Fprintf(&b, "    [<Literal>]\n    let Package = %q\n\n", g.Unit.Package)
	fmt.Fprintf(&b, "    [<Literal>]\n    let Id = 0x%016xUL\n", g.Unit.ProtocolId)
	return []byte(b.String())
}

// file is one schema file's namespace: its emitted declarations in declaration order,
// then its emitted tables.
func (g *Gen) file(f *ir.File) ([]byte, error) {
	b := &Body{}
	b.raw(header(f.Base + ".schema"))
	b.Line("namespace rec %s", g.Namespace)
	b.Line("")
	b.Line("open global.Schema.Runtime")
	for _, d := range f.Decls {
		if !g.Emitted(DeclName(d)) {
			continue
		}
		b.Line("")
		if st, ok := d.(*ir.Struct); ok {
			if err := g.shell(b, st); err != nil {
				return nil, err
			}
			continue
		}
		if err := g.reg.decls[DeclConstruct(d)](g, b, d); err != nil {
			return nil, err
		}
	}
	for _, un := range f.TableUnions {
		if g.Emitted(un.Name) {
			b.Line("")
			if err := g.reg.decls[TUnionTableArm](g, b, un); err != nil {
				return nil, err
			}
		}
	}
	for _, st := range f.Tables {
		if g.Emitted(st.Name) {
			b.Line("")
			g.tableShell(b, st)
		}
	}
	return []byte(b.String()), nil
}

// shell is a `type` declaration's class: a member per field at its birth value, the
// wire bound, and the codec's four entry points. Each field and item is its slot's.
func (g *Gen) shell(b *Body, st *ir.Struct) error {
	name := g.TypeName(st.Name)
	doc(b, st.Doc)
	b.Line("[<Sealed; AllowNullLiteral>]")
	b.Line("type %s() =", name)
	b.In()
	for _, f := range st.Fields {
		c := g.reg.fields[FieldConstructs(f)[0]]
		guard := ""
		if f.Guard != "" {
			guard = " // on the wire when " + f.Guard
		}
		doc(b, f.Doc)
		b.Line("member val %s: %s = %s with get, set%s", g.Member(f.Name), c.Type(g, f), c.Init(g, f), guard)
	}
	if len(st.Fields) > 0 {
		b.Line("")
	}
	bits := ir.MaxBitsStruct(st)
	b.Line("/// The most bytes one value occupies on the wire: %d bits (SPEC §6).", bits)
	b.Line("static member MaxBytes: int = %d", ir.MaxBytes(bits))
	b.Line("")
	b.Line("/// Writes v; raises InvalidValue on a value its contract refuses.")
	b.Line("static member Write(w: Writer, v: %s) : unit =", name)
	b.In()
	if err := g.Items(b, st, st.Items, true); err != nil {
		return err
	}
	b.Line("()")
	b.Out()
	b.Line("")
	b.Line("/// Reads into v; false on a refusal, after which v is unspecified (SPEC §5).")
	b.Line("static member Read(r: Reader, v: %s) : bool =", name)
	b.In()
	if err := g.Items(b, st, st.Items, false); err != nil {
		return err
	}
	b.Line("r.Ok")
	b.Out()
	b.Line("")
	b.Line("/// v as one whole packet.")
	b.Line("static member Encode(v: %s) : byte[] =", name)
	b.Line("    Wire.encode %s.MaxBytes (fun w -> %s.Write(w, v))", name, name)
	b.Line("")
	b.Line("/// One whole packet into v: the read, then the end check (SPEC §5).")
	b.Line("static member Decode(data: byte[], v: %s) : Result<unit, string> =", name)
	b.Line("    Wire.decode data (fun r -> %s.Read(r, v))", name)
	b.Out()
	return nil
}

// Items emits a run of wire items, writing (write) or reading: each field through its
// construct's codec, each other item through its item codec. A branch slot calls back
// here for its two sides.
func (g *Gen) Items(b *Body, st *ir.Struct, items []ir.Item, write bool) error {
	for _, it := range items {
		if fi, ok := it.(*ir.FieldItem); ok {
			if write {
				g.WriteField(b, fi.F, "v."+g.Member(fi.F.Name))
			} else {
				g.ReadField(b, fi.F, "v."+g.Member(fi.F.Name))
			}
			continue
		}
		c, ok := g.reg.items[ItemConstruct(it)]
		if !ok {
			return fmt.Errorf("fsharp: %s: %s", st.Name, missing(ItemConstruct(it)))
		}
		var err error
		if write {
			err = c.Write(g, b, st, it)
		} else {
			err = c.Read(g, b, st, it)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// WriteField emits the write of field f's value at expr through the OUTERMOST
// construct the field uses (an array's codec calls ValueCodec for its elements).
func (g *Gen) WriteField(b *Body, f *ir.Field, expr string) {
	g.reg.fields[FieldConstructs(f)[0]].Write(g, b, f, expr)
}

// ReadField emits the read of field f into the assignable place.
func (g *Gen) ReadField(b *Body, f *ir.Field, place string) {
	g.reg.fields[FieldConstructs(f)[0]].Read(g, b, f, place)
}

// ValueCodec is the codec of one VALUE of f, its array form aside.
func (g *Gen) ValueCodec(f *ir.Field) FieldCodec { return g.reg.fields[ValueConstruct(f)] }

// TableValueCodec is the table codec of one VALUE of f, its array, list, map or
// optional form aside.
func (g *Gen) TableValueCodec(f *ir.Field) TableFieldCodec {
	return g.reg.tableFields[tableValue(f)]
}

// tableShell is a `table` declaration's class: a member per field, its DESCRIPTOR
// (docs/PORTING.md M13: data, built once), and Load and Save through the runtime's
// Tables module and the Dispatch every slot installed into.
func (g *Gen) tableShell(b *Body, st *ir.Struct) {
	name := g.TypeName(st.Name)
	doc(b, st.Doc)
	b.Line("[<Sealed; AllowNullLiteral>]")
	b.Line("type %s() =", name)
	b.In()
	for _, f := range st.Fields {
		c := g.reg.tableFields[TableConstructs(f)[0]]
		doc(b, f.Doc)
		b.Line("member val %s: %s = %s with get, set", g.Member(f.Name), c.Type(g, f), c.Init(g, f))
	}
	b.Line("")
	b.Line("/// The table as data: its wire ids, kinds, accessors and facts (SPEC-TABLES §3).")
	b.Line("static member val Descriptor: TableDesc =")
	b.In()
	b.Line("TableDesc(")
	b.In()
	b.Line("%q,", st.DeclaredName())
	b.Line("0x%016xUL,", ir.TableWireId(st.WireName()))
	b.Line("%t,", st.FixedDeclared)
	b.Line("(fun () -> box (%s())),", name)
	b.Line("[|")
	b.In()
	for _, f := range st.Fields {
		c := g.reg.tableFields[TableConstructs(f)[0]]
		m := g.Member(f.Name)
		typ := c.Type(g, f)
		facts := "readOnlyDict []"
		if c.Facts != nil {
			if fm := c.Facts(g, f); len(fm) > 0 {
				var kv []string
				for _, k := range slices.Sorted(maps.Keys(fm)) {
					kv = append(kv, fmt.Sprintf("%q, %q", k, fm[k]))
				}
				facts = "readOnlyDict [ " + strings.Join(kv, "; ") + " ]"
			}
		}
		nested := "(fun () -> null)"
		if f.Type.Kind == ir.TNamed {
			if ref, ok := f.Type.Ref.(*ir.Struct); ok && ref.IsTable {
				nested = fmt.Sprintf("(fun () -> %s.Descriptor)", g.TypeName(ref.Name))
			}
		}
		b.Line("FieldDesc(%q, 0x%016xUL, %d,", f.Name, ir.TableFieldWireId(f), ir.TableWireFieldKind(f))
		b.Line("    (fun o -> box ((o :?> %s).%s)),", name, m)
		b.Line("    (fun o x -> (o :?> %s).%s <- unbox<%s> x),", name, m, typ)
		b.Line("    (fun () -> box (%s)),", c.Init(g, f))
		b.Line("    %s,", facts)
		b.Line("    %s)", nested)
	}
	b.Out()
	b.Line("|])")
	b.Out()
	b.Out()
	b.Line("")
	b.Line("/// One whole file at this root (THE FIRST BYTE first); raises Refused.")
	b.Line("static member Load(data: byte[], report: LoadReport) : %s =", name)
	b.Line("    Tables.load SchemaDispatch.Table %s.Descriptor data report :?> %s", name, name)
	b.Line("")
	b.Line("/// v in its root's own form; raises InvalidValue.")
	b.Line("static member Save(v: %s) : byte[] =", name)
	b.Line("    Tables.save SchemaDispatch.Table %s.Descriptor (box v)", name)
	b.Out()
}

func doc(b *Body, text string) {
	if text == "" {
		return
	}
	for _, l := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
		b.Line("/// %s", strings.TrimSpace(l))
	}
}

// Body is generated text with an indent, four spaces a level.
type Body struct {
	sb     strings.Builder
	indent int
}

// Line writes one indented line; an empty format writes an empty line.
func (b *Body) Line(format string, args ...any) {
	s := format
	if len(args) > 0 {
		s = fmt.Sprintf(format, args...)
	}
	if s == "" {
		b.sb.WriteString("\n")
		return
	}
	b.sb.WriteString(strings.Repeat("    ", b.indent))
	b.sb.WriteString(s)
	b.sb.WriteString("\n")
}

// In and Out move the indent a level.
func (b *Body) In()  { b.indent++ }
func (b *Body) Out() { b.indent-- }

func (b *Body) raw(s string) { b.sb.WriteString(s) }

// String is the text so far.
func (b *Body) String() string { return b.sb.String() }
