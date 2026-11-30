package fsharp

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/internal/check"
	"github.com/mas-bandwidth/schema/v3/internal/codegen/fsharp/fsharprun"
	"github.com/mas-bandwidth/schema/v3/internal/parser"
	"github.com/mas-bandwidth/schema/v3/ir"
)

func unitOf(t *testing.T, files map[string]string) *ir.Unit {
	t.Helper()
	var src []check.SourceFile
	for _, name := range slices.Sorted(func(yield func(string) bool) {
		for k := range files {
			if !yield(k) {
				return
			}
		}
	}) {
		tree, errs := parser.Parse(name+".schema", []byte(files[name]))
		if len(errs) > 0 {
			t.Fatalf("parse %s: %v", name, errs)
		}
		src = append(src, check.SourceFile{Path: name + ".schema", Name: name + ".schema", Base: name, Bytes: []byte(files[name]), AST: tree})
	}
	u, errs := check.Unit(src)
	if len(errs) > 0 {
		t.Fatalf("check: %v", errs)
	}
	return u
}

// TestSlotsAreTheThirtySixPreWired: every slot has its three files, and at base every
// install answers errUnported.
func TestSlotsAreTheThirtySixPreWired(t *testing.T) {
	t.Parallel()
	if len(Slots) != 36 {
		t.Fatalf("%d slots, want 36", len(Slots))
	}
	for _, s := range Slots {
		for _, f := range []string{SlotFile(s.ID) + ".go", SlotFile(s.ID) + "_test.go", "runtime/" + SlotFile(s.ID) + ".fs"} {
			if _, err := os.Stat(f); err != nil {
				t.Errorf("slot %s: %v", s.ID, err)
			}
		}
	}
	if got := Installed().Unported(); len(got) != 36 {
		t.Errorf("at base every slot is unported; %d are", len(got))
	}
}

// TestRuntimeOrderIsTheEmbeddedRuntime: the runtime's compile order, its fsproj and the
// embedded files are one list.
func TestRuntimeOrderIsTheEmbeddedRuntime(t *testing.T) {
	t.Parallel()
	got, _ := filepath.Glob("runtime/*.fs")
	for i := range got {
		got[i] = filepath.Base(got[i])
	}
	want := slices.Clone(RuntimeOrder())
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("runtime/*.fs %v\nRuntimeOrder %v", got, want)
	}
	proj, err := os.ReadFile("runtime/SchemaRuntime.fsproj")
	if err != nil {
		t.Fatal(err)
	}
	at := 0
	for _, f := range RuntimeOrder() {
		i := strings.Index(string(proj[at:]), `"`+f+`"`)
		if i < 0 {
			t.Fatalf("SchemaRuntime.fsproj lists %s out of RuntimeOrder, or not at all", f)
		}
		at += i
	}
}

// TestBaseRefusesByNameAndPartialRecordsPending: with no slot installed a type with a
// field is refused naming the construct and slot; the partial build emits the empty
// type and records the other.
func TestBaseRefusesByNameAndPartialRecordsPending(t *testing.T) {
	t.Parallel()
	u := unitOf(t, map[string]string{"Wire": "package demo\ntype Empty {\n}\ntype Header {\n  version bits(3)\n}\n"})
	_, err := Generate(u)
	if err == nil || !strings.Contains(err.Error(), "construct bits") || !strings.Contains(err.Error(), "p02-int-bits") {
		t.Fatalf("want a refusal naming bits and p02-int-bits, got %v", err)
	}
	files, err := GenerateWith(u, Options{Partial: true})
	if err != nil {
		t.Fatal(err)
	}
	src := string(files["Wire.fs"])
	if !strings.Contains(src, "type Empty() =") || strings.Contains(src, "type Header") {
		t.Errorf("partial Wire.fs:\n%s", src)
	}
	if !strings.Contains(string(files[PendingFile]), "Header\tHeader.version is construct bits") {
		t.Errorf("pending:\n%s", files[PendingFile])
	}
	for _, f := range []string{CompileOrderFile, ProtocolFile, "runtime/" + RuntimePropsFile, "runtime/SchemaRuntime.fs", "runtime/SchemaDispatch.fs"} {
		if _, ok := files[f]; !ok {
			t.Errorf("missing %s", f)
		}
	}
}

// TestFileOrderPutsADependencyFirst: F# compiles a referenced file first.
func TestFileOrderPutsADependencyFirst(t *testing.T) {
	t.Parallel()
	u := unitOf(t, map[string]string{
		"A": "package demo\ntype Outer {\n  inner Inner\n}\n",
		"B": "package demo\ntype Inner {\n  x bool\n}\n",
	})
	order, err := FileOrder(u)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(order, []string{"B", "A"}) {
		t.Errorf("order %v, want [B A]", order)
	}
}

// TestNamesQuoteKeywordsAndRefuseShellCollisions.
func TestNamesQuoteKeywordsAndRefuseShellCollisions(t *testing.T) {
	t.Parallel()
	if Ident("type") != "``type``" || Ident("Speed") != "Speed" {
		t.Error("Ident does not quote F# keywords alone")
	}
	u := unitOf(t, map[string]string{"Wire": "package demo\ntype T {\n  write bool\n}\n"})
	if err := CheckNames(u); err == nil || !strings.Contains(err.Error(), "T.write") {
		t.Errorf("want the shell collision refused by name, got %v", err)
	}
}

// emptyUnitFiles generates a unit with one empty type: enough for the harness
// to compile the runtime, no slot needed. The serialize-vectors suite rides the
// core runtime alone (docs/PORT-FSHARP.md, THE HARNESS).
func emptyUnitFiles(t *testing.T) map[string][]byte {
	t.Helper()
	u := unitOf(t, map[string]string{"Empty": "package empty\ntype Nothing {\n}\n"})
	files, err := GenerateWith(u, Options{Partial: true})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

// TestFSharpSerializeVectors runs the serialize family corpus through the F#
// Reader/Writer (test/fsharp, Suites/SerializeVectors.fs): 198 accepted or
// refused vectors resolve through the core runtime, and none fails. The rest
// are PENDING — the operations a card has not carried yet (compressed_float,
// fixed, int128, string, uint128, the measure stream) — which is a pending
// count, never a pass and never a failure.
func TestFSharpSerializeVectors(t *testing.T) {
	res := fsharprun.Run(t, fsharprun.Request{
		Generated: emptyUnitFiles(t),
		Suites:    "serialize-vectors",
	})
	if res.Code != 0 {
		t.Fatalf("serialize-vectors exited %d\n%s", res.Code, res.Output)
	}
	pass, fail := fsharprun.PassFail(t, res.Output, "serialize-vectors")
	if pass != 198 {
		t.Errorf("serialize-vectors passed %d vectors, want 198\n%s", pass, res.Output)
	}
	if fail != 0 {
		t.Errorf("serialize-vectors failed %d vectors, want 0\n%s", fail, res.Output)
	}
}

// TestFSharpSerializeVectorsNegativeControl runs the same suite with every
// expected byte string mutated (--sabotage) and requires it to go red: a gate
// that cannot fail proves nothing. It needs the suite to fail some vectors,
// so the pass count above is known to be able to fail.
func TestFSharpSerializeVectorsNegativeControl(t *testing.T) {
	res := fsharprun.Run(t, fsharprun.Request{
		Generated: emptyUnitFiles(t),
		Suites:    "serialize-vectors",
		Sabotage:  true,
	})
	if res.Code == 0 {
		t.Fatalf("the sabotaged serialize-vectors stayed green\n%s", res.Output)
	}
	pass, fail := fsharprun.PassFail(t, res.Output, "serialize-vectors")
	if fail == 0 {
		t.Fatalf("the sabotaged serialize-vectors reported no failure\n%s", res.Output)
	}
	if pass >= 198 {
		t.Errorf("the sabotaged serialize-vectors still passed %d vectors (the sabotage did not reach every case)\n%s", pass, res.Output)
	}
}
