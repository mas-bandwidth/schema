package gotable

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/internal/codegen/golang"
	"github.com/mas-bandwidth/schema/v3/internal/slowtest"
	"github.com/mas-bandwidth/schema/v3/ir"

	"github.com/mas-bandwidth/schema/v3/internal/testproc"
)

// sharedRuntimeDir is the checked-in shared package, relative to this package.
const sharedRuntimeDir = "../../../tables/goruntime"

// TestGoSharedRuntimePackageIsCurrent pins "one source" (docs/SPEC-TABLES.md
// §8.4): tables/goruntime is exactly what the emitter derives, so the package
// and the inline copy cannot drift. SCHEMA_WRITE_GORUNTIME=1 rewrites it (make
// go-runtime).
func TestGoSharedRuntimePackageIsCurrent(t *testing.T) {
	t.Parallel()
	files, err := SharedRuntimeFiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("files is empty: the loop below would check nothing")
	}
	for name, want := range files {
		path := filepath.Join(sharedRuntimeDir, name)
		if slowtest.Rewriting(t, "SCHEMA_WRITE_GORUNTIME") {
			if err := os.MkdirAll(sharedRuntimeDir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, want, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%v (regenerate with make go-runtime)", err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("%s is not what the emitter derives (regenerate with make go-runtime)", path)
		}
	}
}

// sharedProgram saves, loads and damages a fixed unit and a variable unit, and
// prints one OUT line per observation: the wire bytes and the report. The two
// modes must print the same lines.
const sharedFixedSchema = `package probedemo
enum Mode { Fast, Slow }
union Value {
 tally int32 | min = 0, max = 100
 label string(8)
 ping
}
fixed table Root {
 title string(12) = "default"
 mode Mode
 value Value
 scores [..3]int32
 ratio float64 = 0.5
 big uint128
}
`

const sharedFixedTest = `package probedemo
import ("fmt";"testing";"encoding/hex")
func TestShared(t *testing.T) {
 var v Root; RootReset(&v)
 v.TitleLength = 3; copy(v.Title[:], "abc")
 v.Mode = ModeSlow
 v.ScoresCount = 2; v.Scores[0] = 7; v.Scores[1] = -9
 v.Ratio = 1.25
 wire := make([]byte, RootMeasure(&v))
 if RootSave(&v, wire) != int64(len(wire)) { t.Fatal("save") }
 fmt.Printf("OUT wire %s\n", hex.EncodeToString(wire))
 var got Root; var r TableReport
 ok := RootLoad(&got, wire, &r)
 fmt.Printf("OUT load %v %+v %v %d %v\n", ok, r, got.Mode, got.ScoresCount, got.Ratio)
 for n := 0; n < len(wire); n++ {
  var g Root; var rr TableReport
  ok := RootLoad(&g, wire[:n], &rr)
  fmt.Printf("OUT cut %d %v %+v\n", n, ok, rr)
 }
 for i := 0; i < len(wire); i++ {
  b := append([]byte(nil), wire...); b[i] ^= 0xff
  var g Root; var rr TableReport
  ok := RootLoad(&g, b, &rr)
  fmt.Printf("OUT flip %d %v %+v\n", i, ok, rr)
 }
 fmt.Printf("OUT refuse %v %v\n", TableRefuseTruncated.Error(), TableRefuseWireDamaged)
 fmt.Printf("OUT announce %d\n", len(tableAnnouncement))
}
`

const sharedVariableSchema = `package probe
fixed table Child { n int32 = 7 }
table Root {
 numbers []int32
 children []Child
 head *Child
 label string(8)
}
`

const sharedVariableTest = `package probe
import ("fmt";"testing";"encoding/hex";"unsafe")
func TestShared(t *testing.T) {
 var b RootBuilder
 if !b.Init() { t.Fatal("init") }
 defer b.Shutdown()
 v := b.GetRoot()
 for i := 0; i < 40; i++ { *RootNumbersAdd(&b.Main, &v.Numbers) = int32(i * 3) }
 RootChildrenAdd(&b.Main, &v.Children).N = 9
 ChildEmplace(&b.Main, &v.Head).N = 11
 n := RootMeasure(v, &b.Arena)
 wire := make([]byte, n)
 if RootSave(v, wire, &b.Arena) != n { t.Fatal("save") }
 fmt.Printf("OUT wire %s\n", hex.EncodeToString(wire))
 size := RootLoadMeasure(wire)
 raw := make([]byte, size+16)
 off := (-uintptr(unsafe.Pointer(&raw[0]))) & 15
 var r TableReport
 got := RootLoad(raw[off:off+uintptr(size)], wire, &r)
 fmt.Printf("OUT load %v %+v %d\n", got != nil, r, size)
 for c := 0; c < len(wire); c += 3 {
  rr := TableReport{}
  s := RootLoadMeasure(wire[:c])
  fmt.Printf("OUT cut %d %d %+v\n", c, s, rr)
 }
}
`

// sharedRun generates the unit in one mode, compiles it with its tests and
// returns the OUT lines. The shared mode imports tables/goruntime from this
// repository through a replace.
func sharedRun(t *testing.T, u *ir.Unit, testSource string, rt Runtime, edit func(map[string][]byte)) (string, error) {
	t.Helper()
	files, err := golang.Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	tables, err := GenerateRuntime(u, nil, rt)
	if err != nil {
		t.Fatal(err)
	}
	maps.Copy(files, tables)
	if edit != nil {
		edit(files)
	}
	dir := t.TempDir()
	serialize := slowtest.SerializeGo(t, "../../..")
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	files["go.mod"] = []byte(fmt.Sprintf("module probe\n\ngo 1.26\n\nrequire github.com/mas-bandwidth/serialize.go/v2 v2.0.0\nrequire github.com/mas-bandwidth/schema/v3 v3.0.0\nreplace github.com/mas-bandwidth/serialize.go/v2 => %q\nreplace github.com/mas-bandwidth/schema/v3 => %q\n", serialize, root))
	files["values_test.go"] = []byte(testSource)
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// not behind slowtest.Gate: the card's gate names this test and requires it
	// to RUN, and it compiles two small units, as runGenerated does.
	cmd := testproc.Command(t, "go", "test", "-count=1", "-v", ".")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), err
	}
	// go vet's full set, which go test does not run: an adopter's go vet ./...
	// reads the generated unit too (its composites check refuses an unkeyed
	// literal of a struct type another package declares)
	vet := testproc.Command(t, "go", "vet", ".")
	vet.Dir = dir
	if vout, err := vet.CombinedOutput(); err != nil {
		return string(out) + string(vout), fmt.Errorf("go vet: %w", err)
	}
	return string(out), nil
}

func outLines(s string) string {
	var b strings.Builder
	for l := range strings.SplitSeq(s, "\n") {
		if strings.HasPrefix(l, "OUT ") {
			b.WriteString(l + "\n")
		}
	}
	return b.String()
}

var constOverflow = regexp.MustCompile(`overflows|Version`)

// TestGoSharedRuntimeIsOptionalAndEquivalent: the shared runtime is the
// default, standalone is the named option and is untouched, and the same unit
// produces identical wires and reports either way (docs/SPEC-TABLES.md §8.4).
func TestGoSharedRuntimeIsOptionalAndEquivalent(t *testing.T) {
	t.Parallel()
	slowtest.Gate(t, "the Go toolchain (it compiles and runs the generated unit)")
	for _, tc := range []struct{ name, schema, test string }{
		{"fixed", sharedFixedSchema, sharedFixedTest},
		{"variable", sharedVariableSchema, sharedVariableTest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			u := unitFrom(t, tc.schema)

			// standalone is Generate's own output, byte for byte; the default
			// generate (an absent runtime option) is shared instead (§8.4)
			base, err := Generate(u)
			if err != nil {
				t.Fatal(err)
			}
			alone, err := GenerateRuntime(u, nil, RuntimeStandalone)
			if err != nil {
				t.Fatal(err)
			}
			if len(base) != len(alone) {
				t.Fatalf("standalone emits %d files, default %d", len(alone), len(base))
			}
			for name, want := range base {
				if !bytes.Equal(alone[name], want) {
					t.Fatalf("standalone %s differs from the default output", name)
				}
			}
			if r, err := ParseRuntime(""); err != nil || r != RuntimeShared {
				t.Fatalf("an absent option is shared, got %v %v", r, err)
			}
			if _, err := ParseRuntime("bogus"); err == nil || !strings.Contains(err.Error(), "bogus") {
				t.Fatalf("an unknown runtime is refused by name: %v", err)
			}

			// shared drops the machinery and imports the package
			shared, err := GenerateRuntime(u, nil, RuntimeShared)
			if err != nil {
				t.Fatal(err)
			}
			home := runtimeHome(u) + "Table.go"
			if !bytes.Contains(shared[home], []byte(SharedRuntimeImport)) || bytes.Contains(shared[home], []byte("type TableReport struct")) {
				t.Fatalf("%s does not import the shared runtime in place of a copy", home)
			}
			if len(shared[home]) >= len(alone[home]) {
				t.Fatalf("shared %s is %d bytes, standalone %d", home, len(shared[home]), len(alone[home]))
			}
			// Bit codecs stay shared. Vocabulary holds TableMessageShape,
			// which omits QMin and QDelta in a float-free unit.
			localVocabulary := false
			if len(shared) == 0 {
				t.Fatal("shared is empty: the loop below would check nothing")
			}
			for name, src := range shared {
				localVocabulary = localVocabulary || bytes.Contains(src, []byte("func (v *TableVocabulary) Init("))
				for _, copied := range []string{"type TableBitReader struct", "func (r *TableBitReader) Get("} {
					if bytes.Contains(src, []byte(copied)) {
						t.Fatalf("shared %s still carries a copy of %q", name, copied)
					}
				}
			}

			if localVocabulary != (tc.name == "variable") {
				t.Fatalf("wrong vocabulary ownership for %s: local=%t", tc.name, localVocabulary)
			}

			// the same unit, both ways: identical wires and reports
			want, err := sharedRun(t, u, tc.test, RuntimeStandalone, nil)
			if err != nil {
				t.Fatalf("standalone: %v\n%s", err, want)
			}
			got, err := sharedRun(t, u, tc.test, RuntimeShared, nil)
			if err != nil {
				t.Fatalf("shared: %v\n%s", err, got)
			}
			if outLines(want) == "" {
				t.Fatalf("the program printed nothing:\n%s", want)
			}
			if outLines(want) != outLines(got) {
				wl, gl := strings.Split(outLines(want), "\n"), strings.Split(outLines(got), "\n")
				for i := range wl {
					if i >= len(gl) || wl[i] != gl[i] {
						t.Fatalf("standalone and shared disagree at line %d\nstandalone: %s\nshared:     %s", i, wl[i], gl[min(i, len(gl)-1)])
					}
				}
				t.Fatalf("standalone and shared disagree: %d lines against %d", len(wl), len(gl))
			}

			// a unit built against another runtime does not compile, whichever
			// way the two differ
			for _, edit := range []struct{ name, from, to string }{
				{"runtime newer", `goruntime\.Version - 0x[0-9a-f]{16}`, "goruntime.Version - 0xffffffffffffffff"},
				{"runtime older", `0x[0-9a-f]{16} - goruntime\.Version`, "0x0000000000000000 - goruntime.Version"},
			} {
				out, err := sharedRun(t, u, tc.test, RuntimeShared, func(files map[string][]byte) {
					re := regexp.MustCompile(edit.from)
					if !re.Match(files[home]) {
						t.Fatalf("%s: the unit asserts no version", home)
					}
					files[home] = re.ReplaceAll(files[home], []byte(edit.to))
				})
				if err == nil || !constOverflow.MatchString(out) {
					t.Fatalf("%s: a version mismatch must be a compile error, got err=%v\n%s", edit.name, err, out)
				}
			}
		})
	}
}

// TestGoSharedRuntimeCoversTheCorpora: every single-file table schema of the
// repository's corpora generates with runtime=shared (a declaration the unit
// spells differently from the package is an error, never a silent second
// copy), its standalone output is Generate's output byte for byte, and the
// shared home file is smaller than the standalone one. The count guard keeps
// an emptied glob from passing.
func TestGoSharedRuntimeCoversTheCorpora(t *testing.T) {
	// every table corpus through the shared runtime: 73 s alone on a loaded
	// bench and cancelled at the two-minute cap there, so it runs nightly
	slowtest.Gate(t, "every table corpus through the shared runtime")
	t.Parallel()
	paths, err := filepath.Glob("../../../tables/*/*.schema")
	if err != nil {
		t.Fatal(err)
	}
	more, err := filepath.Glob("../../../tables/pack/*/*.schema")
	if err != nil {
		t.Fatal(err)
	}
	witnesses, err := filepath.Glob("../../../testdata/conformance/feature-witnesses/*/*.schema")
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, path := range append(append(paths, more...), witnesses...) {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		u, err := rtProbeUnit(string(src))
		if err != nil {
			continue // it needs a sibling file
		}
		base, err := Generate(u)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if len(base) == 0 {
			continue
		}
		alone, err := GenerateRuntime(u, nil, RuntimeStandalone)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		for name, want := range base {
			if !bytes.Equal(alone[name], want) {
				t.Fatalf("%s: standalone %s differs from Generate's output", path, name)
			}
		}
		shared, err := GenerateRuntime(u, nil, RuntimeShared)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		home := runtimeHome(u) + "Table.go"
		if len(shared[home]) >= len(alone[home]) {
			t.Fatalf("%s: shared %s is %d bytes, standalone %d", path, home, len(shared[home]), len(alone[home]))
		}
		checked++
	}
	if checked < 20 {
		t.Fatalf("only %d corpus units were checked", checked)
	}
}

// TestGoSharedRuntimeIsTheDefault pins the default (docs/SPEC-TABLES.md §8.4):
// the shared runtime is what an absent, empty or "shared" option means, and a
// default generate imports it instead of carrying the table-independent
// machinery locally. The standalone witness shows the same unit with
// runtime=standalone still emits that machinery.
func TestGoSharedRuntimeIsTheDefault(t *testing.T) {
	t.Parallel()
	for _, v := range []string{"", "shared"} {
		if r, err := ParseRuntime(v); err != nil || r != RuntimeShared {
			t.Fatalf("runtime=%q is shared by default, got %v %v", v, r, err)
		}
	}
	if r, err := ParseRuntime("standalone"); err != nil || r != RuntimeStandalone {
		t.Fatalf("runtime=standalone is the named standalone option, got %v %v", r, err)
	}
	if _, err := ParseRuntime("embedded"); err == nil || !strings.Contains(err.Error(), "embedded") || !strings.Contains(err.Error(), "§8.4") {
		t.Fatalf("an unknown runtime is refused by name citing §8.4: %v", err)
	}

	u := unitFrom(t, "package probe\nfixed table Pos { x int32\ny int32 }\n")
	rt, err := ParseRuntime("")
	if err != nil {
		t.Fatal(err)
	}
	shared, err := GenerateRuntime(u, nil, rt)
	if err != nil {
		t.Fatal(err)
	}
	alone, err := GenerateRuntime(u, nil, RuntimeStandalone)
	if err != nil {
		t.Fatal(err)
	}
	home := runtimeHome(u) + "Table.go"
	if !bytes.Contains(shared[home], []byte(SharedRuntimeImport)) {
		t.Fatalf("the default %s does not import %s", home, SharedRuntimeImport)
	}
	if bytes.Contains(shared[home], []byte("type TableReport struct")) {
		t.Fatalf("the default %s still carries the runtime's machinery locally", home)
	}
	if !bytes.Contains(alone[home], []byte("type TableReport struct")) {
		t.Fatalf("runtime=standalone %s does not carry the runtime's machinery locally", home)
	}
	if bytes.Contains(alone[home], []byte(SharedRuntimeImport)) {
		t.Fatalf("runtime=standalone %s imports the shared runtime", home)
	}
}

func TestGoSharedRuntimeAllConstructs(t *testing.T) {
	t.Parallel()
	const schema = `package probe
fixed table IntegrityChild | integrity = "crc32c" { n int32 = 7 }
table ArrayOnly | json = "array" { items [..2]string(8) | total = 8 }
table Rich | integrity = "crc32c", forms = "wire,json,cook" {
	needed int32 | required, min = -10, max = 10
	stamped timestamp
	note *string
	notes []?string
	tags [..2]?string(8) | total = 8
	lookup ?map[string]?int32
	child IntegrityChild
}
`
	u, err := rtProbeUnit(schema)
	if err != nil {
		t.Fatal(err)
	}
	alone, err := GenerateRuntime(u, nil, RuntimeStandalone)
	if err != nil {
		t.Fatalf("GenerateRuntime standalone: %v", err)
	}
	shared, err := GenerateRuntime(u, nil, RuntimeShared)
	if err != nil {
		t.Fatalf("GenerateRuntime shared: %v", err)
	}
	home := runtimeHome(u) + "Table.go"
	if !bytes.Contains(shared[home], []byte(SharedRuntimeImport)) {
		t.Fatalf("shared %s does not import %s", home, SharedRuntimeImport)
	}
	if len(shared[home]) >= len(alone[home]) {
		t.Fatalf("shared %s (%d bytes) is not smaller than standalone (%d bytes)", home, len(shared[home]), len(alone[home]))
	}
}
