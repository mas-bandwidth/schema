//go:build schema_leg_lobster2

package lobster2

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mas-bandwidth/schema/v3/internal/check"
	"github.com/mas-bandwidth/schema/v3/internal/parser"
	"github.com/mas-bandwidth/schema/v3/ir"
)

// lobster2run writes the runtime, the given files (the emitted sources and the
// main driver) into a fresh t.TempDir(), then runs them with the Lobster
// v2026.8 interpreter under a 60 second timeout. It fails the test on a
// non-zero exit, returning stdout and stderr otherwise. It never skips: a
// missing interpreter is a failure.
func lobster2run(t *testing.T, files map[string][]byte) (string, string) {
	t.Helper()
	dir := t.TempDir()
	write := func(name string, data []byte) {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	write("wire.lobster", RuntimeSource())
	for name, data := range files {
		write(name, data)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, lobsterBin(), filepath.Join(dir, "main.lobster"))
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("lobster %s failed: %v\nstdout:\n%s\nstderr:\n%s",
			lobsterBin(), err, stdout.String(), stderr.String())
	}
	return stdout.String(), stderr.String()
}

// lobsterBin locates the Lobster v2026.8 interpreter: the LOBSTER environment
// variable, $HOME/sdk/lobster-v2026.8/bin/lobster, then the PATH.
func lobsterBin() string {
	if p := os.Getenv("LOBSTER"); p != "" {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	home, err := os.UserHomeDir()
	if err == nil {
		for _, p := range []string{
			filepath.Join(home, "sdk", "lobster-v2026.8", "bin", "lobster"),
			"/opt/nova/sdk/lobster-v2026.8/bin/lobster",
		} {
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				return p
			}
		}
	}
	if p, err := exec.LookPath("lobster"); err == nil {
		return p
	}
	return "lobster"
}

// compileUnit lowers a single-file schema string to IR through the real
// parser and checker, so the reserved words and the wire projection are the
// ones the compiler itself uses.
func compileUnit(t *testing.T, schema string) *ir.Unit {
	t.Helper()
	f, perrs := parser.Parse("Probe.schema", []byte(schema))
	if len(perrs) > 0 {
		t.Fatalf("parse: %v", perrs)
	}
	u, cerrs := check.Unit([]check.SourceFile{{
		Path:  "Probe.schema",
		Name:  "Probe.schema",
		Base:  "Probe",
		Bytes: []byte(schema),
		AST:   f,
	}})
	if len(cerrs) > 0 {
		t.Fatalf("check: %v", cerrs)
	}
	return u
}

func fixture(t *testing.T, rel string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return data
}

// TestPacketWireProbebits reads the canonical probebits golden (a 9-bit, a
// 33-bit, a 64-bit, a full-range uint32 and a full-range uint64 field, 202
// bits total), writes it back through the runtime and requires byte-identical
// output and the matching logical bit count (docs/PACKET-WIRE-ALGORITHM §6).
func TestPacketWireProbebits(t *testing.T) {
	probe := fixture(t, filepath.Join("testdata", "wire", "probebits.bin"))
	bits := strings.TrimSpace(string(fixture(t, filepath.Join("testdata", "wire", "probebits.bits"))))
	out, _ := lobster2run(t, map[string][]byte{
		"probebits.bin": probe,
		"main.lobster": []byte(`
import wire
let data = read_file("probebits.bin")
assert data != nil
let r = bitreader { data: data, num_bytes: data.length }
let small = r.get_value(9)
let boundary = r.get_value(33)
let wide = r.get_value(64)
let sensor = r.get_value(32)
let nonce = r.get_value(64)
assert not r.failed
assert r.bits_read == ` + bits + `
assert r.end()
let w = bitwriter {}
w.put_value(small, 9)
w.put_value(boundary, 33)
w.put_value(wide, 64)
w.put_value(sensor, 32)
w.put_value(nonce, 64)
let bytes = w.finish()
assert w.bits_written == ` + bits + `
assert bytes == data
print "PROBEBITS OK"
`),
	})
	if !strings.Contains(out, "PROBEBITS OK") {
		t.Fatalf("missing marker in stdout:\n%s", out)
	}
}

// TestPacketEnd proves the three packet-end vectors: exact.bin is accepted as
// the value 3 with a 3-bit logical count, padding.bin is refused for its
// non-zero unused bits, and trailing.bin is refused for its extra whole byte.
func TestPacketEnd(t *testing.T) {
	exact := fixture(t, filepath.Join("testdata", "wire", "packet-end", "exact.bin"))
	padding := fixture(t, filepath.Join("testdata", "wire", "packet-end", "padding.bin"))
	trailing := fixture(t, filepath.Join("testdata", "wire", "packet-end", "trailing.bin"))
	out, _ := lobster2run(t, map[string][]byte{
		"exact.bin":    exact,
		"padding.bin":  padding,
		"trailing.bin": trailing,
		"main.lobster": []byte(`
import wire
def read_end(bytes) -> string:
    let r = bitreader { data: bytes, num_bytes: bytes.length }
    let v = r.get_bits(3)
    if r.failed:
        return "refused"
    if not r.end():
        return "refused"
    return "accepted value={v}"
let exact = read_file("exact.bin")
let padding = read_file("padding.bin")
let trailing = read_file("trailing.bin")
assert exact != nil and padding != nil and trailing != nil
assert read_end(exact) == "accepted value=3"
assert read_end(padding) == "refused"
assert read_end(trailing) == "refused"
print "PACKET-END OK"
`),
	})
	if !strings.Contains(out, "PACKET-END OK") {
		t.Fatalf("missing marker in stdout:\n%s", out)
	}
}

// TestLEB128Refusals proves the canonical unsigned LEB128 reader refuses the
// non-minimal 0x80 0x00 spelling of zero, a tenth byte with a bit above the
// 64th, and an encoding past ten bytes (docs/SPEC-TABLES.md §3).
func TestLEB128Refusals(t *testing.T) {
	out, _ := lobster2run(t, map[string][]byte{
		"main.lobster": []byte(`
import wire
// non-minimal: 0x80 0x00 spells zero in two bytes; only 0x00 is legal.
let r1 = bytereader { data: "\x80\x00" }
let v1, ok1 = get_leb128(r1)
assert not ok1
// minimal zero is accepted.
let r0 = bytereader { data: "\x00" }
let v0, ok0 = get_leb128(r0)
assert ok0 and v0 == 0
// a tenth byte carrying a value bit above the 64th is refused.
let r2 = bytereader { data: "\xff\xff\xff\xff\xff\xff\xff\xff\xff\x02" }
let v2, ok2 = get_leb128(r2)
assert not ok2
// a full 64-bit value is the ten-byte maximum and is accepted.
let r3 = bytereader { data: "\xff\xff\xff\xff\xff\xff\xff\xff\xff\x01" }
let v3, ok3 = get_leb128(r3)
assert ok3 and v3 == 0xffffffffffffffff
// an eleventh byte is refused.
let r4 = bytereader { data: "\x80\x80\x80\x80\x80\x80\x80\x80\x80\x80\x00" }
let v4, ok4 = get_leb128(r4)
assert not ok4
print "LEB128 OK"
`),
	})
	if !strings.Contains(out, "LEB128 OK") {
		t.Fatalf("missing marker in stdout:\n%s", out)
	}
}

// TestUTF8Surrogate proves strict UTF-8: a lone surrogate encoded as
// ED A0 80 is refused, while a valid two-byte and four-byte sequence pass
// (docs/PACKET-WIRE-ALGORITHM §3.6, Unicode Table 3-7).
func TestUTF8Surrogate(t *testing.T) {
	out, _ := lobster2run(t, map[string][]byte{
		"main.lobster": []byte(`
import wire
assert not utf8_ok("\xED\xA0\x80")
assert not utf8_ok("\xED\xBF\xBF")
assert utf8_ok("\xC2\xA2")
assert utf8_ok("\xF0\x9F\x92\xA9")
assert utf8_ok("hello")
print "UTF8 OK"
`),
	})
	if !strings.Contains(out, "UTF8 OK") {
		t.Fatalf("missing marker in stdout:\n%s", out)
	}
}

// TestEmptyPacketRoundTrip emits an empty packet type and round-trips it: the
// body is zero bits and the empty read accepts the empty byte string.
func TestEmptyPacketRoundTrip(t *testing.T) {
	u := compileUnit(t, "package probe\ntype Empty\n{\n}\n")
	files, err := Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := files["Probe.lobster"]; !ok {
		t.Fatalf("Generate omitted Probe.lobster; emitted %v", keysOf(files))
	}
	files["main.lobster"] = []byte(`
import Probe
let bytes = empty_write(Empty {})
assert bytes.length == 0
let v, rep = empty_read(bytes)
assert rep.err == none
assert rep.bits == 0
print "EMPTY PACKET OK"
`)
	out, _ := lobster2run(t, files)
	if !strings.Contains(out, "EMPTY PACKET OK") {
		t.Fatalf("missing marker in stdout:\n%s", out)
	}
}

// TestScalarPacketRoundTrip emits a bool plus bare uint8..uint64 packet and
// round-trips every field, including a full-range uint64 whose bit pattern is
// negative in the host cell.
func TestScalarPacketRoundTrip(t *testing.T) {
	u := compileUnit(t, `package probe
type Scalar
{
    a bool
    b uint8
    c uint16
    d uint32
    e uint64
}
`)
	files, err := Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	files["main.lobster"] = []byte(`
import Probe
let v = Scalar { a: 1, b: 200, c: 60000, d: 3000000000, e: 0xffffffffffffffff }
let bytes = scalar_write(v)
let v2, rep = scalar_read(bytes)
assert rep.err == none
assert v2.a == v.a
assert v2.b == v.b
assert v2.c == v.c
assert v2.d == v.d
assert v2.e == v.e
let v3, rep3 = scalar_read(scalar_write(Scalar { a: 0, b: 0, c: 0, d: 0, e: 0 }))
assert rep3.err == none
assert v3.a == 0 and v3.b == 0 and v3.c == 0 and v3.d == 0 and v3.e == 0
print "SCALAR PACKET OK"
`)
	out, _ := lobster2run(t, files)
	if !strings.Contains(out, "SCALAR PACKET OK") {
		t.Fatalf("missing marker in stdout:\n%s", out)
	}
}

// TestEmptyForm1TableRoundTrip emits an empty form-1 table and round-trips it:
// the file is the ten canonical bytes (form byte, zero reference, zero entry
// count) and the load accepts it.
func TestEmptyForm1TableRoundTrip(t *testing.T) {
	u := compileUnit(t, "package probe\ntable EmptyTable\n{\n}\n")
	files, err := Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	files["main.lobster"] = []byte(`
import Probe
let saved = empty_table_save(EmptyTable {})
assert saved.length == 10
assert read_uint8_le(saved, 0) == 1
assert read_uint8_le(saved, 1) == 0
let v, rep = empty_table_load(saved)
assert rep.err == none
let saved2 = empty_table_save(EmptyTable {})
assert saved2 == saved
print "EMPTY TABLE OK"
`)
	out, _ := lobster2run(t, files)
	if !strings.Contains(out, "EMPTY TABLE OK") {
		t.Fatalf("missing marker in stdout:\n%s", out)
	}
}

// TestScalarForm1TableRoundTrip emits a bool plus bare uint8..uint64 form-1
// table and round-trips every field, including a full-range uint64 id value.
func TestScalarForm1TableRoundTrip(t *testing.T) {
	u := compileUnit(t, `package probe
table ScalarTable
{
    flag  bool
    count uint8
    total uint64
}
`)
	files, err := Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	files["main.lobster"] = []byte(`
import Probe
let v = ScalarTable { flag: 1, count: 200, total: 0xffffffffffffffff }
let saved = scalar_table_save(v)
let v2, rep = scalar_table_load(saved)
assert rep.err == none
assert v2.flag == v.flag
assert v2.count == v.count
assert v2.total == v.total
let v3, rep3 = scalar_table_load(scalar_table_save(ScalarTable { flag: 0, count: 0, total: 0 }))
assert rep3.err == none
assert v3.flag == 0 and v3.count == 0 and v3.total == 0
print "SCALAR TABLE OK"
`)
	out, _ := lobster2run(t, files)
	if !strings.Contains(out, "SCALAR TABLE OK") {
		t.Fatalf("missing marker in stdout:\n%s", out)
	}
}

// TestForm3HeaderFraming proves the form-3 header core: the form byte, the
// seven reserved bytes held to zero, the layout hash and length, and the
// by-direction refusals (previous_form, reserved_not_zero).
func TestForm3HeaderFraming(t *testing.T) {
	out, _ := lobster2run(t, map[string][]byte{
		"main.lobster": []byte(`
import wire
let layout = form3_empty_layout("EmptyFixed")
let hash = fnv1a64(layout)
let bytes = form3_write_header(hash, layout)
assert bytes.length == 20 + layout.length
let rep = form3_open(bytes)
assert rep.err == none
let bad = write_int8_le(bytes, 1, 1)
assert form3_open(bad).err == refused
let prev = write_int8_le(bytes, 0, 1)
assert form3_open(prev).err == refused
print "FORM3 OK"
`),
	})
	if !strings.Contains(out, "FORM3 OK") {
		t.Fatalf("missing marker in stdout:\n%s", out)
	}
}

// TestNegativeControlNonzeroPadding is the write-side negative control: a
// valid three-bit packet is mutated to set its five unused bits, and the read
// refuses it as non-zero padding (docs/PACKET-WIRE-ALGORITHM §1.2).
func TestNegativeControlNonzeroPadding(t *testing.T) {
	out, _ := lobster2run(t, map[string][]byte{
		"main.lobster": []byte(`
import wire
let w = bitwriter {}
w.put_bits(3, 3)
let exact = w.finish()
assert exact.length == 1
assert read_uint8_le(exact, 0) == 0x03
let mutated = write_int8_le(exact, 0, read_uint8_le(exact, 0) | 0xF8)
let r = bitreader { data: mutated, num_bytes: mutated.length }
let v = r.get_bits(3)
assert not r.failed and v == 3
assert not r.end()
print "NEGATIVE CONTROL OK"
`),
	})
	if !strings.Contains(out, "NEGATIVE CONTROL OK") {
		t.Fatalf("missing marker in stdout:\n%s", out)
	}
}

func keysOf(files map[string][]byte) []string {
	out := make([]string, 0, len(files))
	for k := range files {
		out = append(out, k)
	}
	return out
}
