//go:build schema_leg_go2

package go2

import (
	"context"
	"embed"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed runtime.go.tmpl
var runtimeTmpl string

//go:embed runtime/*.go.tmpl
var runtimeSlotTmpls embed.FS

// go2run writes a standalone temporary Go module (go.mod with zero external
// deps) holding the emitted .go files, the embedded runtime template rendered
// as .go, and the oracle test source, then runs `go test -count=1 ./...`. It
// never skips: a compiler is installed in the SDK, and the point of the
// foundation suite is that the generated module builds and passes.
func go2run(t *testing.T, pkg string, generated map[string][]byte, testSrc string) {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module go2test\n\ngo 1.26\n")
	writeFile(t, filepath.Join(dir, "runtime.go"), strings.ReplaceAll(runtimeTmpl, "{{.Package}}", pkg))
	entries, err := runtimeSlotTmpls.ReadDir("runtime")
	if err != nil {
		t.Fatalf("read runtime slots: %v", err)
	}
	for _, e := range entries {
		data, err := runtimeSlotTmpls.ReadFile("runtime/" + e.Name())
		if err != nil {
			t.Fatalf("read runtime slot %s: %v", e.Name(), err)
		}
		writeFile(t, filepath.Join(dir, strings.TrimSuffix(e.Name(), ".tmpl")), strings.ReplaceAll(string(data), "{{.Package}}", pkg))
	}
	for name, data := range generated {
		writeFile(t, filepath.Join(dir, name), string(data))
	}
	writeFile(t, filepath.Join(dir, "oracle_test.go"), testSrc)

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test", "-count=1", "./...")
	cmd.Dir = dir
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go test failed: %v\n%s", err, out)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("no caller")
	}
	return filepath.Join(filepath.Dir(thisFile), "..", "..", "..")
}

func fixtureBytes(t *testing.T, rel string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot(t), "testdata", "wire", rel))
	if err != nil {
		t.Fatalf("read fixture %s: %v", rel, err)
	}
	return b
}

// fixtureText returns a .bits companion file trimmed of its trailing newline,
// so the matching logical bit count can be asserted against the reader rather
// than hardcoded in the oracle.
func fixtureText(t *testing.T, rel string) string {
	t.Helper()
	return strings.TrimSpace(string(fixtureBytes(t, rel)))
}

func byteLiteral(b []byte) string {
	var sb strings.Builder
	sb.WriteString("[]byte{")
	for i, c := range b {
		if i > 0 {
			sb.WriteString(", ")
		}
		fmt.Fprintf(&sb, "0x%02x", c)
	}
	sb.WriteString("}")
	return sb.String()
}

// ---- in-memory unit construction ----

func makeStruct(name string, fields ...*ir.Field) *ir.Struct {
	st := &ir.Struct{Name: name, Fields: fields}
	for _, f := range fields {
		st.Items = append(st.Items, &ir.FieldItem{F: f})
	}
	return st
}

func makeTable(name string, fields ...*ir.Field) *ir.Struct {
	st := makeStruct(name, fields...)
	st.IsTable = true
	return st
}

func packetUnit(pkg string, structs ...*ir.Struct) *ir.Unit {
	f := &ir.File{Base: "Packet"}
	u := &ir.Unit{Package: pkg, Files: []*ir.File{f}, Structs: map[string]*ir.Struct{}, Tables: map[string]*ir.Struct{}}
	for _, st := range structs {
		f.Decls = append(f.Decls, st)
		u.Structs[st.Name] = st
	}
	return u
}

func tableUnit(pkg string, tables ...*ir.Struct) *ir.Unit {
	f := &ir.File{Base: "Tables"}
	u := &ir.Unit{Package: pkg, Files: []*ir.File{f}, Structs: map[string]*ir.Struct{}, Tables: map[string]*ir.Struct{}}
	for _, t := range tables {
		f.Tables = append(f.Tables, t)
		u.Tables[t.Name] = t
	}
	return u
}

func boolField(name string) *ir.Field {
	return &ir.Field{Name: name, Type: ir.FieldType{Kind: ir.TBool}}
}

func bitsField(name string, n int) *ir.Field {
	return &ir.Field{Name: name, Type: ir.FieldType{Kind: ir.TBits, Width: n}}
}

func uintField(name string, width int) *ir.Field {
	return &ir.Field{Name: name, Type: ir.FieldType{Kind: ir.TInt, Width: width}}
}

func rangedUintField(name string, width int, min, max int64) *ir.Field {
	f := &ir.Field{Name: name, Type: ir.FieldType{Kind: ir.TInt, Width: width}}
	f.HasIntRange = true
	f.IntMin = big.NewInt(min)
	f.IntMax = big.NewInt(max)
	return f
}

// ---- the oracle suite ----

func TestPacketEndFixtures(t *testing.T) {
	u := packetUnit("foundation", makeStruct("End", rangedUintField("value", 8, 0, 5)))
	gen, err := Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	exact := byteLiteral(fixtureBytes(t, "packet-end/exact.bin"))
	exactBits := fixtureText(t, "packet-end/exact.bits")
	testSrc := `package foundation

import "testing"

func TestPacketEndOracle(t *testing.T) {
	exact := ` + exact + `
	v, err := ReadEnd(exact)
	if err != nil {
		t.Fatalf("exact.bin refused: %v", err)
	}
	if v.Value != 3 {
		t.Fatalf("exact.bin value = %d, want 3", v.Value)
	}
	// exact.bits names the packet's logical bit count: a reader must consume
	// exactly that many bits, not a wider value that decodes the same byte.
	r := NewBitReader(exact)
	raw, ok := r.GetValue(3)
	if !ok || raw != 3 {
		t.Fatalf("raw read = %d ok=%v, want 3", raw, ok)
	}
	if r.BitsRead() != ` + exactBits + ` {
		t.Fatalf("reader consumed %d bits, want ` + exactBits + `", r.BitsRead())
	}
	// padding.bin: the final byte's five unused bits are set
	if _, err := ReadEnd([]byte{0xfb}); err == nil {
		t.Fatalf("padding.bin accepted")
	}
	// trailing.bin: one whole byte left after the object
	if _, err := ReadEnd([]byte{0x03, 0xff}); err == nil {
		t.Fatalf("trailing.bin accepted")
	}
	// the negative control: write a valid packet, then mutate the tail padding
	// to nonzero and require the reader to refuse it
	out, err := (&End{Value: 3}).Write()
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 1 || out[0] != 0x03 {
		t.Fatalf("Write = %x, want 03", out)
	}
	mutated := []byte{out[0] | 0xF8}
	if _, err := ReadEnd(mutated); err == nil {
		t.Fatalf("mutated nonzero padding accepted")
	}
}
`
	go2run(t, "foundation", gen, testSrc)
}

func TestPacketRoundTrip(t *testing.T) {
	scalar := makeStruct("Scalar",
		boolField("on"),
		uintField("u8", 8),
		uintField("u16", 16),
		uintField("u32", 32),
		uintField("u64", 64),
		bitsField("raw", 13),
		rangedUintField("level", 8, 0, 200),
	)
	empty := makeStruct("Heartbeat")
	u := packetUnit("foundation", scalar, empty)
	gen, err := Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	testSrc := `package foundation

import "testing"

func TestScalarRoundTrip(t *testing.T) {
	v := &Scalar{On: true, U8: 0xAB, U16: 0xCDEF, U32: 0x89ABCDEF, U64: 0x0123456789ABCDEF, Raw: 0x1FFF, Level: 42}
	out, err := v.Write()
	if err != nil {
		t.Fatal(err)
	}
	got, err := ReadScalar(out)
	if err != nil {
		t.Fatal(err)
	}
	if got != *v {
		t.Fatalf("round-trip mismatch:\n got %+v\nwant %+v", got, v)
	}
	// a fresh value is all defaults and round-trips too
	out2, err := (&Scalar{}).Write()
	if err != nil {
		t.Fatal(err)
	}
	got2, err := ReadScalar(out2)
	if err != nil {
		t.Fatal(err)
	}
	if got2.On || got2.U8 != 0 || got2.U16 != 0 || got2.U32 != 0 || got2.U64 != 0 || got2.Raw != 0 || got2.Level != 0 {
		t.Fatalf("default round-trip mismatch: %+v", got2)
	}
}

func TestEmptyPacket(t *testing.T) {
	out, err := (&Heartbeat{}).Write()
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 0 {
		t.Fatalf("empty packet wrote %d bytes, want 0", len(out))
	}
	if _, err := ReadHeartbeat(out); err != nil {
		t.Fatalf("empty packet read refused: %v", err)
	}
	// a trailing byte is refused
	if _, err := ReadHeartbeat([]byte{0x00}); err == nil {
		t.Fatalf("empty packet accepted a trailing byte")
	}
}
`
	go2run(t, "foundation", gen, testSrc)
}

func TestProbebits(t *testing.T) {
	data := byteLiteral(fixtureBytes(t, "probebits.bin"))
	bits := fixtureText(t, "probebits.bits")
	testSrc := `package foundation

import (
	"bytes"
	"testing"
)

func TestProbebitsOracle(t *testing.T) {
	data := ` + data + `
	r := NewBitReader(data)
	small, ok := r.GetValue(9)
	if !ok || small != 511 {
		t.Fatalf("small = %d ok=%v, want 511", small, ok)
	}
	boundary, ok := r.GetValue(33)
	if !ok || boundary != 0x1ffffffff {
		t.Fatalf("boundary = %d ok=%v, want 0x1ffffffff", boundary, ok)
	}
	wide, ok := r.GetValue(64)
	if !ok || wide != 0xfedcba9876543210 {
		t.Fatalf("wide = %x ok=%v, want 0xfedcba9876543210", wide, ok)
	}
	sensor, ok := r.GetValue(32)
	if !ok || sensor != 0xffffffff {
		t.Fatalf("sensor = %x ok=%v, want 0xffffffff", sensor, ok)
	}
	nonce, ok := r.GetValue(64)
	if !ok || nonce != 0xffffffffffffffff {
		t.Fatalf("nonce = %x ok=%v, want 0xffffffffffffffff", nonce, ok)
	}
	if !r.Finish() {
		t.Fatalf("probebits.bin refused at the end")
	}
	if r.BitsRead() != ` + bits + ` {
		t.Fatalf("bits read = %d, want ` + bits + `", r.BitsRead())
	}
	w := NewBitWriter(make([]byte, 32))
	w.PutValue(small, 9)
	w.PutValue(boundary, 33)
	w.PutValue(wide, 64)
	w.PutValue(sensor, 32)
	w.PutValue(nonce, 64)
	if !bytes.Equal(w.Finish(), data) {
		t.Fatalf("re-encode mismatch:\n got %x\nwant %x", w.Finish(), data)
	}
}
`
	go2run(t, "foundation", nil, testSrc)
}

func TestLeb128(t *testing.T) {
	testSrc := `package foundation

import (
	"bytes"
	"testing"
)

func TestLeb128Canonical(t *testing.T) {
	// non-minimal: 0x80 0x00 spells zero in two bytes
	buf := []byte{0x80, 0x00}
	pos := 0
	if _, ok := GetUleb128(buf, &pos); ok {
		t.Fatal("non-minimal zero accepted")
	}
	// overflow: ten bytes whose tenth carries a bit above the 64th
	buf = []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x02}
	pos = 0
	if _, ok := GetUleb128(buf, &pos); ok {
		t.Fatal("overflow accepted")
	}
	// a tenth byte that continues is malformed too
	buf = []byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80}
	pos = 0
	if _, ok := GetUleb128(buf, &pos); ok {
		t.Fatal("eleven-byte continuation accepted")
	}
	for _, tc := range []struct {
		v   uint64
		enc []byte
	}{
		{0, []byte{0x00}},
		{127, []byte{0x7f}},
		{128, []byte{0x80, 0x01}},
		{300, []byte{0xac, 0x02}},
		{1 << 63, []byte{0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x01}},
		{1<<64 - 1, []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x01}},
	} {
		var enc []byte
		enc = AppendUleb128(enc, tc.v)
		if !bytes.Equal(enc, tc.enc) {
			t.Fatalf("encode %d = %x, want %x", tc.v, enc, tc.enc)
		}
		pos := 0
		got, ok := GetUleb128(enc, &pos)
		if !ok || got != tc.v || pos != len(enc) {
			t.Fatalf("decode %x = %d ok=%v pos=%d, want %d", enc, got, ok, pos, tc.v)
		}
	}
}
`
	go2run(t, "foundation", nil, testSrc)
}

func TestUTF8Surrogate(t *testing.T) {
	testSrc := `package foundation

import "testing"

func TestUTF8RefusesSurrogates(t *testing.T) {
	if ValidUTF8([]byte{0xED, 0xA0, 0x80}) {
		t.Fatal("lone high surrogate accepted")
	}
	if ValidUTF8([]byte{0xED, 0xBF, 0xBF}) {
		t.Fatal("lone low surrogate accepted")
	}
	if ValidUTF8([]byte{0xC0, 0x80}) {
		t.Fatal("overlong NUL accepted")
	}
	if ValidUTF8([]byte{0xFF}) {
		t.Fatal("0xFF accepted")
	}
	if !ValidUTF8([]byte("schema")) {
		t.Fatal("valid ASCII refused")
	}
	if !ValidUTF8([]byte{0xF0, 0x9F, 0x98, 0x80}) {
		t.Fatal("valid U+1F600 refused")
	}
	if !ValidUTF8([]byte{0x00}) {
		t.Fatal("NUL is valid UTF-8 (the interior-null rule is separate)")
	}
}
`
	go2run(t, "foundation", nil, testSrc)
}

func TestEmptyForm1TableRoundTrip(t *testing.T) {
	u := tableUnit("foundation", makeTable("Empty"))
	gen, err := Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	testSrc := `package foundation

import (
	"bytes"
	"testing"
)

func TestEmptyTable(t *testing.T) {
	out, err := (&Empty{}).Save()
	if err != nil {
		t.Fatal(err)
	}
	// form byte 1, the zero-reference terminator, and an eight-byte zero count.
	want := []byte{1, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	if !bytes.Equal(out, want) {
		t.Fatalf("Save = %x, want %x", out, want)
	}
	var report LoadReport
	if _, err := LoadEmpty(out, &report); err != nil {
		t.Fatalf("Load refused: %v (report %+v)", err, report)
	}
	if report.Refused {
		t.Fatalf("report refused: %s", report.Reason)
	}
}
`
	go2run(t, "foundation", gen, testSrc)
}

func TestScalarTableRoundTrip(t *testing.T) {
	u := tableUnit("foundation", makeTable("Scalar",
		boolField("a"),
		uintField("b", 8),
		uintField("c", 32),
		uintField("d", 64),
	))
	gen, err := Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	testSrc := `package foundation

import (
	"bytes"
	"testing"
)

func TestScalarTable(t *testing.T) {
	v := &Scalar{A: true, B: 42, C: 0xDEADBEEF, D: 0x0123456789ABCDEF}
	out, err := v.Save()
	if err != nil {
		t.Fatal(err)
	}
	var report LoadReport
	got, err := LoadScalar(out, &report)
	if err != nil {
		t.Fatalf("Load refused: %v (report %+v)", err, report)
	}
	if got.A != v.A || got.B != v.B || got.C != v.C || got.D != v.D {
		t.Fatalf("round-trip mismatch:\n got %+v\nwant %+v", got, v)
	}
	// all-default elides to the empty file
	out2, err := (&Scalar{}).Save()
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{1, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	if !bytes.Equal(out2, want) {
		t.Fatalf("all-default Save = %x, want %x", out2, want)
	}
}
`
	go2run(t, "foundation", gen, testSrc)
}

func TestSkeletonFixture(t *testing.T) {
	u := &ir.Unit{Package: "hello", ProtocolId: 0x11, Files: []*ir.File{{Base: "Hello"}},
		Structs: map[string]*ir.Struct{}, Tables: map[string]*ir.Struct{}}
	files, err := Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	name := "Hello." + ext
	got, ok := files[name]
	if !ok {
		t.Fatalf("Generate omitted %s", name)
	}
	text := string(got)
	for _, want := range []string{
		"Code generated by the schema compiler from Hello.schema",
		"Schema: https://github.com/mas-bandwidth/schema",
		"hello",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
}
