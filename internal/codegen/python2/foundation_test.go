//go:build schema_leg_python2

package python2

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// python2run writes the given files (the runtime, any generated modules, and
// the fixtures) plus the main script into a fresh t.TempDir, then runs
// `python3 main.py` there with a 60s timeout. The script's stdout is
// returned; a nonzero exit, a timeout, or a missing python3 fails the test.
// It never skips.
func python2run(t *testing.T, files map[string][]byte, main string) string {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Fatalf("python3 is required for the foundation oracle suite: %v", err)
	}
	dir := t.TempDir()
	files["main.py"] = []byte(main)
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "python3", "main.py")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatalf("python3 main.py timed out (60s):\n%s", out)
	}
	if err != nil {
		t.Fatalf("python3 main.py failed: %v\n%s", err, out)
	}
	return string(out)
}

func runtimeFile() map[string][]byte {
	return map[string][]byte{RuntimeFile: Runtime()}
}

func wirePath(rel ...string) string {
	return filepath.Join(append([]string{"..", "..", "..", "testdata", "wire"}, rel...)...)
}

func readWire(t *testing.T, rel ...string) []byte {
	t.Helper()
	b, err := os.ReadFile(wirePath(rel...))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestPacketProbeBits proves the LSB-first, low-32-first packet wire against
// the C++ golden: read the 202-bit ProbeBits packet, land every field, and
// write it back byte-identical.
func TestPacketProbeBits(t *testing.T) {
	probe := readWire(t, "probebits.bin")
	files := runtimeFile()
	files["probebits.bin"] = probe
	const main = `from _schema_runtime import PacketReader, PacketWriter

data = open("probebits.bin", "rb").read()
r = PacketReader(data, len(data))
assert r.get_bits(9) == 511
assert r.get_value(33) == 8589934591
assert r.get_value(64) == 0xFEDCBA9876543210
assert r.get_value(32) == 0xFFFFFFFF
assert r.get_value(64) == 0xFFFFFFFFFFFFFFFF
assert r.bits_read == 202
r.end()

w = PacketWriter(32)
w.put_bits(511, 9)
w.put_value(8589934591, 33)
w.put_value(0xFEDCBA9876543210, 64)
w.put_value(0xFFFFFFFF, 32)
w.put_value(0xFFFFFFFFFFFFFFFF, 64)
assert w.finish() == data
print("ok")
`
	if out := python2run(t, files, main); out != "ok\n" {
		t.Fatalf("unexpected output: %q", out)
	}
}

// TestPacketEnd proves the END rule: exact.bin accepted, padding.bin refused
// (nonzero tail padding), trailing.bin refused (a whole byte left over).
func TestPacketEnd(t *testing.T) {
	files := runtimeFile()
	files["exact.bin"] = readWire(t, "packet-end", "exact.bin")
	files["padding.bin"] = readWire(t, "packet-end", "padding.bin")
	files["trailing.bin"] = readWire(t, "packet-end", "trailing.bin")
	const main = `from _schema_runtime import PacketReader, Refused

exact = open("exact.bin", "rb").read()
r = PacketReader(exact, len(exact))
assert r.get_bits(3) == 3
assert r.bits_read == 3
r.end()

padding = open("padding.bin", "rb").read()
r = PacketReader(padding, len(padding))
assert r.get_bits(3) == 3
try:
    r.end()
except Refused as e:
    assert e.args[0] == "nonzero padding"
else:
    raise AssertionError("padding.bin was accepted")

trailing = open("trailing.bin", "rb").read()
r = PacketReader(trailing, len(trailing))
assert r.get_bits(3) == 3
try:
    r.end()
except Refused as e:
    assert e.args[0] == "trailing bytes"
else:
    raise AssertionError("trailing.bin was accepted")
print("ok")
`
	if out := python2run(t, files, main); out != "ok\n" {
		t.Fatalf("unexpected output: %q", out)
	}
}

// TestLeb128 proves the canonical unsigned LEB128: non-minimal and overflow
// encodings are refused, the one spelling of every value round-trips.
func TestLeb128(t *testing.T) {
	const main = `from _schema_runtime import uleb128_encode, uleb128_decode, Refused

assert uleb128_encode(0) == b"\x00"
assert uleb128_encode(1) == b"\x01"
assert uleb128_encode(127) == b"\x7f"
assert uleb128_encode(128) == b"\x80\x01"
assert uleb128_encode(300) == b"\xac\x02"
assert uleb128_encode(0xFFFFFFFFFFFFFFFF) == b"\xff" * 9 + b"\x01"

def refuses(buf):
    try:
        uleb128_decode(buf, 0)
    except Refused:
        return
    raise AssertionError("accepted malformed leb128: %r" % (buf,))

# non-minimal zero: 0x80 0x00 spells zero in two bytes
refuses(b"\x80\x00")
# non-minimal one: 0x81 0x00 spells one in two bytes
refuses(b"\x81\x00")
# ten continuation bytes: overflow
refuses(b"\xff" * 10)
# tenth byte with a bit above the 64th value bit
refuses(b"\xff" * 9 + b"\x02")
# truncated
refuses(b"\x80")
print("ok")
`
	if out := python2run(t, runtimeFile(), main); out != "ok\n" {
		t.Fatalf("unexpected output: %q", out)
	}
}

// TestUTF8 proves the strict UTF-8 content rule: a lone surrogate is refused,
// valid text is accepted.
func TestUTF8(t *testing.T) {
	const main = `from _schema_runtime import validate_utf8, Refused

validate_utf8(b"")
validate_utf8(b"hello")
validate_utf8(b"\xc3\xa9")          # U+00E9
validate_utf8(b"\xf0\x9f\x98\x80")  # U+1F600

# a lone surrogate encoded in UTF-8 (U+D800 -> 0xED 0xA0 0x80)
try:
    validate_utf8(b"\xed\xa0\x80")
except Refused:
    pass
else:
    raise AssertionError("accepted an encoded surrogate")

# overlong slash
try:
    validate_utf8(b"\xc0\xaf")
except Refused:
    pass
else:
    raise AssertionError("accepted an overlong form")

# 0xFE
try:
    validate_utf8(b"\xfe")
except Refused:
    pass
else:
    raise AssertionError("accepted 0xFE")
print("ok")
`
	if out := python2run(t, runtimeFile(), main); out != "ok\n" {
		t.Fatalf("unexpected output: %q", out)
	}
}

func field(name string, t ir.FieldType) *ir.Field {
	return &ir.Field{Name: name, Type: t}
}

func uintType(width int) ir.FieldType {
	return ir.FieldType{Kind: ir.TInt, Signed: false, Width: width}
}

func boolType() ir.FieldType {
	return ir.FieldType{Kind: ir.TBool}
}

// TestGeneratedPacketRoundTrip emits a unit with an empty type and a
// bool/uint8..uint64 scalar type, then round-trips both through python3.
func TestGeneratedPacketRoundTrip(t *testing.T) {
	heartbeat := &ir.Struct{Name: "Heartbeat"}
	scalar := &ir.Struct{
		Name: "Scalar",
		Fields: []*ir.Field{
			field("a", uintType(8)),
			field("b", uintType(16)),
			field("c", uintType(32)),
			field("d", uintType(64)),
			field("e", boolType()),
		},
	}
	u := &ir.Unit{
		Package: "foundation",
		Files: []*ir.File{{
			Base:  "Scalar",
			Decls: []ir.Decl{heartbeat, scalar},
		}},
		Structs: map[string]*ir.Struct{"Heartbeat": heartbeat, "Scalar": scalar},
	}
	files, err := Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	const main = `from Scalar import Heartbeat, Scalar
from _schema_runtime import PacketReader, PacketWriter

h = Heartbeat()
w = PacketWriter(8)
h._write(w)
buf = w.finish()
assert buf == b""
r = PacketReader(buf, len(buf))
h2 = Heartbeat()
h2._read(r)
r.end()
assert h2 == h

s = Scalar()
s.a = 200
s.b = 60000
s.c = 4000000000
s.d = 0xFEDCBA9876543210
s.e = True
w = PacketWriter(32)
s._write(w)
buf = w.finish()
r = PacketReader(buf, len(buf))
s2 = Scalar()
s2._read(r)
r.end()
assert s2 == s
assert s2.e is True
print("ok")
`
	if out := python2run(t, files, main); out != "ok\n" {
		t.Fatalf("unexpected output: %q", out)
	}
}

// TestGeneratedTableRoundTrip emits a unit with an empty table and a scalar
// table, saves both, and proves the empty save is the canonical empty
// form-1 file (graph_empty.bin).
func TestGeneratedTableRoundTrip(t *testing.T) {
	empty := &ir.Struct{Name: "Empty", IsTable: true}
	scalar := &ir.Struct{
		Name:    "Scalar",
		IsTable: true,
		Fields:  []*ir.Field{field("count", uintType(32))},
	}
	u := &ir.Unit{
		Package: "foundation",
		Files: []*ir.File{{
			Base:   "Tbl",
			Tables: []*ir.Struct{empty, scalar},
		}},
		Tables: map[string]*ir.Struct{"Empty": empty, "Scalar": scalar},
	}
	files, err := Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	files["empty.bin"] = readWire(t, "tables", "graph_empty.bin")
	const main = `from Tbl import Empty, Scalar
from _schema_runtime import LoadReport

expected = open("empty.bin", "rb").read()

e = Empty()
assert e.save() == expected

report = LoadReport()
e2 = Empty()
e2.load(expected, report)
assert not report.malformed

s = Scalar()
s.count = 123456
buf = s.save()
report = LoadReport()
s2 = Scalar()
s2.load(buf, report)
assert not report.malformed
assert s2.count == 123456

# a defaulted scalar elides to the empty file too
s3 = Scalar()
assert s3.save() == expected
print("ok")
`
	if out := python2run(t, files, main); out != "ok\n" {
		t.Fatalf("unexpected output: %q", out)
	}
}

// TestNegativeControlPadding mutates a valid packet's unused tail padding and
// proves the reader refuses it in a fresh t.TempDir.
func TestNegativeControlPadding(t *testing.T) {
	files := runtimeFile()
	const main = `from _schema_runtime import PacketReader, PacketWriter, Refused

w = PacketWriter(8)
w.put_bits(3, 3)
valid = w.finish()
assert valid == b"\x03"
r = PacketReader(valid, len(valid))
assert r.get_bits(3) == 3
r.end()

mutated = bytes([valid[0] | 0xF8])
r = PacketReader(mutated, len(mutated))
assert r.get_bits(3) == 3
try:
    r.end()
except Refused as e:
    assert e.args[0] == "nonzero padding"
else:
    raise AssertionError("mutated padding was accepted")
print("ok")
`
	if out := python2run(t, files, main); out != "ok\n" {
		t.Fatalf("unexpected output: %q", out)
	}
}
