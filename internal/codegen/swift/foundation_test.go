// The Swift foundation's own oracle (docs/PORT-SWIFT.md, THE PACKET CORE CUT):
// the runtime is proven against the committed wire pins by compiling it with
// the pinned toolchain and running the probe (fixtures/FoundationMain.swift)
// that reads them back and re-encodes them byte for byte, and the emitter's
// generated package is proven to build. Each probe runs in t.TempDir() with a
// 60s timeout, no network and no sleeps.
package swift

import (
	"embed"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/swift/swiftrun"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed fixtures
var foundationFixtures embed.FS

// foundationMain is the probe's main.swift: it imports nothing, runs the
// checks and exits nonzero on a failure.
func foundationMain(t *testing.T) []byte {
	t.Helper()
	data, err := foundationFixtures.ReadFile("fixtures/FoundationMain.swift")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// foundationInputs is the probe package: the runtime, the probe main, and the
// wire pins the probe reads.
func foundationInputs(t *testing.T) map[string][]byte {
	t.Helper()
	rt, err := Runtime()
	if err != nil {
		t.Fatal(err)
	}
	root, err := swiftrun.RepoRoot()
	if err != nil {
		t.Fatal(err)
	}
	inputs := map[string][]byte{
		"SchemaRuntime.swift": rt["SchemaRuntime.swift"],
		"SchemaTables.swift":  rt["SchemaTables.swift"],
		"main.swift":          foundationMain(t),
	}
	for _, rel := range []string{
		"testdata/wire/probebits.bin",
		"testdata/wire/probebits.bits",
		"testdata/wire/packet-end/exact.bin",
		"testdata/wire/packet-end/exact.bits",
		"testdata/wire/packet-end/padding.bin",
		"testdata/wire/packet-end/padding.bits",
		"testdata/wire/packet-end/trailing.bin",
		"testdata/wire/packet-end/trailing.bits",
	} {
		b, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatal(err)
		}
		inputs[rel] = b
	}
	return inputs
}

func swiftSources() []string {
	return []string{"SchemaRuntime.swift", "SchemaTables.swift", "main.swift"}
}

// TestSwiftFoundationOracle proves the runtime against probebits.bin, the
// packet-end fixtures, canonical LEB128, lone-surrogate UTF-8, an empty/scalar
// packet round-trip and an empty Form-1 table round-trip.
func TestSwiftFoundationOracle(t *testing.T) {
	dir := t.TempDir()
	stdout := swiftrun.Run(t, dir, foundationInputs(t), swiftSources())
	if !strings.Contains(string(stdout), "PASS") {
		t.Errorf("the probe did not print PASS:\n%s", stdout)
	}
}

// TestSwiftFoundationNegativeControlAlign mutates BitReader.align to ignore
// nonzero padding and requires the probe to catch it: the align refusal is the
// one check the probe watches, and this proves it can go red.
func TestSwiftFoundationNegativeControlAlign(t *testing.T) {
	dir := t.TempDir()
	inputs := foundationInputs(t)
	const needle = `if v != 0 { throw SchemaRefused("padding_not_zero") }`
	src := string(inputs["SchemaRuntime.swift"])
	mutated := strings.Replace(src, needle, `_ = v`, 1)
	if mutated == src {
		t.Fatal("the align mutation did not apply: the needle moved")
	}
	inputs["SchemaRuntime.swift"] = []byte(mutated)
	stdout, stderr, err := swiftrun.Try(t, dir, inputs, swiftSources())
	if err == nil {
		t.Fatal("the sabotaged align still passed: the oracle does not watch the align refusal")
	}
	if !strings.Contains(stdout+stderr, "align nonzero padding") {
		t.Errorf("the sabotaged align did not turn the align refusal red:\nstdout:\n%s\nstderr:\n%s", stdout, stderr)
	}
}

// foundationUnit is the smallest unit that exercises the carried surface: a
// packet struct (bool, bare uint8..uint64, const/reserved/align) and a table
// (bool and bare int8..uint64).
func foundationUnit() *ir.Unit {
	on := &ir.Field{Name: "on", Type: ir.FieldType{Kind: ir.TBool}}
	count := &ir.Field{Name: "count", Type: ir.FieldType{Kind: ir.TInt, Signed: false, Width: 8}}
	bigField := &ir.Field{Name: "big", Type: ir.FieldType{Kind: ir.TInt, Signed: false, Width: 64}}
	probe := &ir.Struct{
		Name:   "ProbeBits",
		Fields: []*ir.Field{on, count, bigField},
		Items: []ir.Item{
			&ir.ConstItem{Value: big.NewInt(0xAB), Bits: 8},
			&ir.FieldItem{F: on},
			&ir.ReservedItem{Bits: 5},
			&ir.AlignItem{},
			&ir.FieldItem{F: count},
			&ir.FieldItem{F: bigField},
		},
	}
	shipOn := &ir.Field{Name: "alive", Type: ir.FieldType{Kind: ir.TBool}}
	delta := &ir.Field{Name: "delta", Type: ir.FieldType{Kind: ir.TInt, Signed: true, Width: 32}}
	nav := &ir.Field{Name: "nav", Type: ir.FieldType{Kind: ir.TInt, Signed: false, Width: 64}}
	ship := &ir.Struct{
		Name:    "Ship",
		IsTable: true,
		Fields:  []*ir.Field{shipOn, delta, nav},
		Items: []ir.Item{
			&ir.FieldItem{F: shipOn},
			&ir.FieldItem{F: delta},
			&ir.FieldItem{F: nav},
		},
	}
	return &ir.Unit{
		Package:    "example",
		ProtocolId: 0x11,
		Files: []*ir.File{{
			Base:   "Probe",
			Decls:  []ir.Decl{probe},
			Tables: []*ir.Struct{ship},
		}},
	}
}

// TestSwiftEmitterShell holds the emitter's carried surface: the generated
// package names the Swift 6 tools version, the runtime rides under
// Sources/SchemaGen/, and each struct shell carries exactly its scalar fields.
func TestSwiftEmitterShell(t *testing.T) {
	files, err := Generate(foundationUnit())
	if err != nil {
		t.Fatal(err)
	}
	manifest := string(files["Package.swift"])
	if !strings.Contains(manifest, "swift-tools-version: 6.0") {
		t.Errorf("Package.swift does not name swift-tools-version 6.0:\n%s", manifest)
	}
	probe := string(files["Sources/SchemaGen/Probe.swift"])
	for _, want := range []string{
		"Code generated by the schema compiler from Probe.schema",
		"Schema: https://github.com/mas-bandwidth/schema",
		"public struct ProbeBits",
		"public var on: Bool",
		"public var count: UInt8",
		"public var big: UInt64",
		"public struct Ship",
		"public var alive: Bool",
		"public var delta: Int32",
		"public var nav: UInt64",
	} {
		if !strings.Contains(probe, want) {
			t.Errorf("Sources/SchemaGen/Probe.swift missing %q:\n%s", want, probe)
		}
	}
	for _, rt := range []string{"SchemaRuntime.swift", "SchemaTables.swift"} {
		if _, ok := files["Sources/SchemaGen/"+rt]; !ok {
			t.Errorf("Generate omitted the runtime file %s", rt)
		}
	}
}

// TestSwiftEmitterPackageCompiles proves the emitted package is a valid Swift 6
// package: swift build over Package.swift and Sources/SchemaGen/.
func TestSwiftEmitterPackageCompiles(t *testing.T) {
	files, err := Generate(foundationUnit())
	if err != nil {
		t.Fatal(err)
	}
	inputs := map[string][]byte{}
	for name, data := range files {
		inputs[name] = data
	}
	out, err := swiftrun.Build(t, t.TempDir(), inputs)
	if err != nil {
		t.Fatalf("the generated package does not build: %v\n%s", err, out)
	}
}

// TestSwiftEmitterRefusesUnportedSlots: a field of a kind the foundation does
// not carry is refused by name through the slot registry, not emitted as a
// broken shell.
func TestSwiftEmitterRefusesUnportedSlots(t *testing.T) {
	str := &ir.Field{Name: "name", Type: ir.FieldType{Kind: ir.TString, Size: 8}}
	u := &ir.Unit{
		Package:    "example",
		ProtocolId: 0x11,
		Files: []*ir.File{{
			Base: "Chat",
			Decls: []ir.Decl{&ir.Struct{
				Name:   "Chat",
				Fields: []*ir.Field{str},
				Items:  []ir.Item{&ir.FieldItem{F: str}},
			}},
		}},
	}
	if _, err := Generate(u); err == nil {
		t.Fatal("Generate accepted a string field at the foundation layer")
	} else if !strings.Contains(err.Error(), "string") {
		t.Errorf("the refusal does not name the string slot: %v", err)
	}
}
