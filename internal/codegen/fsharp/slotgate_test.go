package fsharp

import (
	"testing"

	"github.com/mas-bandwidth/schema/v3/internal/check"
	"github.com/mas-bandwidth/schema/v3/internal/codegen/fsharp/fsharprun"
	"github.com/mas-bandwidth/schema/v3/internal/parser"
)

// slotGate is a slot's gate (docs/PORT-FSHARP.md, REMAINING 1): the first half
// is wired — the slot must be installed, so every gate fails at base
// `unimplemented: <slot>` — and the second half, the slot's vectors through the
// F# harness, is the slotSpecs entry below. A gate that reaches the second half
// synthesizes the slot's twin vectors (Suites/Synth.fs for the packet slots,
// Suites/TableRows.fs for the table and fixed slots), runs them under the
// pinned .NET SDK, and requires every case to pass.
func slotGate(t *testing.T, id string) {
	t.Helper()
	requireInstalled(t, id)
	runSlotVectors(t, id, false)
}

// slotNegativeControl is a slot's negative control: the same vectors with every
// expected answer mutated (the harness's --sabotage). A gate that cannot fail
// proves nothing, so it requires the run to go red.
func slotNegativeControl(t *testing.T, id string) {
	t.Helper()
	requireInstalled(t, id)
	runSlotVectors(t, id, true)
}

func requireInstalled(t *testing.T, id string) {
	t.Helper()
	s, ok := SlotByID(id)
	if !ok {
		t.Fatalf("no slot %s", id)
	}
	if err := s.Install(NewRegistry()); err != nil {
		t.Fatalf("%v", err)
	}
}

// slotSpec is one slot's gate vectors.
type slotSpec struct {
	surface string // packet, table or fixed
	// schema is the twin unit's source: one .schema file of types that use the
	// slot's construct (and, for a table slot, only scaffold scalars besides).
	schema string
	// synth is the --synth cases (Suites/Synth.fs) for a packet slot, tab
	// separated per line: case, type, accept|refuse, hex or -, consumed or -,
	// steps or -, values or -.
	synth string
	// rows is the --rows selection of MANIFEST instance rows a table or fixed
	// slot owns (by name), "" until the slot's card names them.
	rows string
}

// slotSpecs is every slot's vectors (docs/PORT-FSHARP.md, REMAINING 1). The
// packet slots' synth cases follow the SPEC §4.3 twin table: the twin steps
// are spelled through Ops/Core.fs, so no byte is hand-written. The table and
// fixed slots run the manifest's own instance rows; each card names the rows
// its construct's closure reaches.
var slotSpecs = map[string]slotSpec{
	// packet
	"p01-const-enum-flags": {
		surface: "packet",
		schema: `package synth
enum Kind {
    alpha
    beta
    gamma
}
flags Ability {
    fly
    swim
}
type Tagged {
    kind Kind
    ab Ability
}
`,
		synth: "p01-enum-flags\tSynth.Tagged\taccept\t-\t4\tint 0 2;bits 2\t1|3\n",
	},
	"p02-int-bits": {
		surface: "packet",
		schema: `package synth
type Bits {
    v bits(7)
}
type Packed {
    ok bool
    n uint8
}
`,
		synth: "p02-bits7\tSynth.Bits\taccept\t-\t7\tbits 7\t100\n" +
			"p02-bool-u8\tSynth.Packed\taccept\t-\t9\tbool;bits 8\ttrue|1\n",
	},
	"p03-ranged-int": {
		surface: "packet",
		schema: `package synth
type Ranged {
    x int8 | min = -50, max = 50
}
`,
		synth: "p03-ranged\tSynth.Ranged\taccept\t-\t7\tint -50 50\t10\n",
	},
	"p04-floats-compressed": {
		surface: "packet",
		schema: `package synth
type Floats {
    f float32
    q float32 | min = -180, max = 180, resolution = 0.01
}
`,
		synth: "p04-float\tSynth.Floats\taccept\t-\t-\tfloat;compressed_float -180 180 0.01\t0x3F800000|0.5\n",
	},
	"p05-int128-fixed": {
		surface: "packet",
		schema: `package synth
type Wide {
    n uint128
    f fixed(8, 8) | min = -1, max = 1
}
`,
		synth: "p05-uint128-fixed\tSynth.Wide\taccept\t-\t-\tuint128;fixed 8 8 -1 1\t0x00000000000000000000000000000001|0.5\n",
	},
	"p06-strings-bytes": {
		surface: "packet",
		schema: `package synth
type Text {
    s string(8)
    b bytes(4)
}
`,
		synth: "p06-string-bytes\tSynth.Text\taccept\t-\t-\tstring 8;bytes 4\thi|ca fe\n",
	},
	"p07-packet-arrays": {
		surface: "packet",
		schema: `package synth
type Fixed {
    a [3]uint8
}
type Counted {
    c [..4]uint8
}
`,
		synth: "p07-fixed\tSynth.Fixed\taccept\t-\t24\tbits 24\t0x010203\n" +
			"p07-counted\tSynth.Counted\taccept\t-\t-\tbits 8;bits 16\t2|0x0102\n",
	},
	"p08-packet-structs-unions": {
		surface: "packet",
		schema: `package synth
type Inner {
    x uint8
}
type Outer {
    inner Inner
}
union Shape {
    point Inner
}
type Holder {
    shape Shape
}
`,
		synth: "p08-struct\tSynth.Outer\taccept\t-\t8\tbits 8\t7\n" +
			"p08-union\tSynth.Holder\taccept\t-\t-\tint 0 1;bits 8\t1|7\n",
	},

	// table — each card names the MANIFEST instance rows its construct's
	// closure reaches; the t01 scalar scaffold stands under every one.
	"t01-table-scalars":              {surface: "table", schema: tableScalarSchema, rows: ""},
	"t02-table-floats":               {surface: "table", schema: tableScalarSchema, rows: ""},
	"t03-table-int128-fixed":         {surface: "table", schema: tableScalarSchema, rows: ""},
	"t04-table-strings-bytes":        {surface: "table", schema: tableScalarSchema, rows: ""},
	"t05-table-blobs":                {surface: "table", schema: tableScalarSchema, rows: ""},
	"t06-table-by-value-pointers":    {surface: "table", schema: tableScalarSchema, rows: ""},
	"t07-table-fixed-counted-arrays": {surface: "table", schema: tableScalarSchema, rows: ""},
	"t08-table-unbounded-lists":      {surface: "table", schema: tableScalarSchema, rows: ""},
	"t09-table-pointer-lists":        {surface: "table", schema: tableScalarSchema, rows: ""},
	"t10-table-keyed-arrays":         {surface: "table", schema: tableScalarSchema, rows: ""},
	"t11-table-maps":                 {surface: "table", schema: tableScalarSchema, rows: ""},
	"t12-table-optionals":            {surface: "table", schema: tableScalarSchema, rows: ""},
	"t13-table-unions-table-arms":    {surface: "table", schema: tableScalarSchema, rows: ""},
	"t14-table-unions-any-arm":       {surface: "table", schema: tableScalarSchema, rows: ""},
	"t15-table-packet-types":         {surface: "table", schema: tableScalarSchema, rows: ""},
	"t16-table-64bit-id-vocab":       {surface: "table", schema: tableScalarSchema, rows: ""},
	"t17-table-defaults-renames":     {surface: "table", schema: tableScalarSchema, rows: ""},
	"t18-table-widening-evolution":   {surface: "table", schema: tableScalarSchema, rows: ""},
	"t19-table-retain-unknown":       {surface: "table", schema: tableScalarSchema, rows: ""},
	"t20-table-message-form":         {surface: "table", schema: tableScalarSchema, rows: ""},
	"t21-table-json-read":            {surface: "table", schema: tableScalarSchema, rows: ""},
	"t22-table-json-write":           {surface: "table", schema: tableScalarSchema, rows: ""},

	// fixed — each card names the manifest rows (block, cook, report, ...) its
	// form's closure reaches.
	"f01-fixed-form-core":        {surface: "fixed", schema: tableScalarSchema, rows: ""},
	"f02-fixed-form-evolution":   {surface: "fixed", schema: tableScalarSchema, rows: ""},
	"f03-block-form":             {surface: "fixed", schema: tableScalarSchema, rows: ""},
	"f04-cook-form":              {surface: "fixed", schema: tableScalarSchema, rows: ""},
	"f05-reflection-descriptors": {surface: "fixed", schema: tableScalarSchema, rows: ""},
	"f06-cards-table":            {surface: "fixed", schema: tableScalarSchema, rows: ""},
}

// tableScalarSchema is the twin table every table and fixed slot's gate
// generates: one table whose fields are the t01 scalar kinds (the scaffold),
// so a slot that lands generates a unit it can load and save.
const tableScalarSchema = `package synth
table Scalars {
    ok bool
    n int32
    u uint64
    t timestamp
}
`

// runSlotVectors builds the slot's registry (its install plus its surface's
// scaffold), generates the twin unit, and runs the harness over the slot's
// vectors. It is reached only once the slot is installed.
func runSlotVectors(t *testing.T, id string, sabotage bool) {
	t.Helper()
	s, ok := SlotByID(id)
	if !ok {
		t.Fatalf("no slot %s", id)
	}
	spec, ok := slotSpecs[id]
	if !ok {
		t.Fatalf("slot %s has no slotSpecs entry", id)
	}
	reg := NewRegistry()
	if err := s.Install(reg); err != nil {
		t.Fatalf("%v", err)
	}
	selection, installScaffold := scaffoldFor(id, spec.surface)
	installScaffold(reg)

	files := generateSpecUnit(t, spec.schema, reg)
	req := fsharprun.Request{Generated: files, Sabotage: sabotage}
	switch spec.surface {
	case "packet":
		req.Suites = "synth"
		req.Synth = spec.synth
	default:
		req.Suites = "table-rows"
		req.Rows = spec.rows
	}
	if selection != "" {
		req.Scaffold = []string{selection}
	}
	res := fsharprun.Run(t, req)
	if sabotage {
		if res.Code == 0 {
			t.Fatalf("slot %s negative control stayed green\n%s", id, res.Output)
		}
		return
	}
	if res.Code != 0 {
		t.Fatalf("slot %s vectors exited %d\n%s", id, res.Code, res.Output)
	}
}

// generateSpecUnit parses the twin unit and generates it (partial) through reg.
func generateSpecUnit(t *testing.T, source string, reg *Registry) map[string][]byte {
	t.Helper()
	var src []check.SourceFile
	tree, errs := parser.Parse("synth.schema", []byte(source))
	if len(errs) > 0 {
		t.Fatalf("parse synth schema: %v", errs)
	}
	src = append(src, check.SourceFile{Path: "synth.schema", Name: "synth.schema", Base: "synth", Bytes: []byte(source), AST: tree})
	u, errs := check.Unit(src)
	if len(errs) > 0 {
		t.Fatalf("check synth schema: %v", errs)
	}
	files, err := GenerateRegistry(u, Options{Partial: true}, reg)
	if err != nil {
		t.Fatal(err)
	}
	return files
}
