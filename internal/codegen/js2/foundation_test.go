//go:build schema_leg_js2

package js2

import (
	"context"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// js2run stages the runtime and the given files into a fresh t.TempDir() and
// runs the entry module with node (Node v26), under a 60s timeout. It never
// skips: node is the wall's pinned interpreter and a missing one is a failure.
func js2run(t *testing.T, files map[string]string, entry string, args ...string) string {
	t.Helper()
	files["runtime.mjs"] = string(RuntimeSource())
	return runNode(t, files, entry, args...)
}

// runNode writes files into a fresh t.TempDir() and runs `node <entry> <args>`.
func runNode(t *testing.T, files map[string]string, entry string, args ...string) string {
	t.Helper()
	dir := t.TempDir()
	for name, src := range files {
		if name == "" || strings.Contains(name, "..") {
			t.Fatalf("js2run: bad file name %q", name)
		}
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	argv := append([]string{entry}, args...)
	cmd := exec.CommandContext(ctx, "node", argv...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatalf("js2run timed out after 60s\n%s", out)
	}
	if err != nil {
		t.Fatalf("node %s failed: %v\n%s", strings.Join(argv, " "), err, out)
	}
	return string(out)
}

// fixtureHex returns a testdata/wire fixture's bytes as lowercase hex.
func fixtureHex(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", rel))
	if err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(data)
}

func fixtureBits(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", rel))
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(data))
}

// TestPacketBitRoundTripProbebits proves the LSB-first, low-32-first packet
// stream against the probebits oracle: the five fields decode to their known
// values, the bit count matches, and re-encoding is byte-identical.
func TestPacketBitRoundTripProbebits(t *testing.T) {
	prog := `
import { BitReader, BitWriter } from "./runtime.mjs";
const data = new Uint8Array(process.argv[2].match(/../g).map((h) => parseInt(h, 16)));
const bits = Number(process.argv[3]);

const r = new BitReader(data, data.length);
const small = r.getBits(9);
const boundary = r.getValue(33);
const wide = r.getValue(64);
const sensor = r.getBits(32);
const nonce = r.getValue(64);

if (small !== 511) throw new Error("small got " + small);
if (boundary !== 8589934591n) throw new Error("boundary got " + boundary);
if (wide !== 0xfedcba9876543210n) throw new Error("wide got " + wide);
if (sensor !== 4294967295) throw new Error("sensor got " + sensor);
if (nonce !== 18446744073709551615n) throw new Error("nonce got " + nonce);
if (r.bitsRead !== bits) throw new Error("bits got " + r.bitsRead + " want " + bits);

const w = new BitWriter();
w.putBits(small, 9);
w.putValue(boundary, 33);
w.putValue(wide, 64);
w.putBits(sensor, 32);
w.putValue(nonce, 64);
const out = w.finish();
if (out.length !== data.length) throw new Error("length " + out.length);
for (let i = 0; i < out.length; i++) if (out[i] !== data[i]) throw new Error("byte " + i);
console.log("OK " + bits);
`
	got := js2run(t, map[string]string{"probebits.mjs": prog}, "probebits.mjs",
		fixtureHex(t, "testdata/wire/probebits.bin"), fixtureBits(t, "testdata/wire/probebits.bits"))
	if strings.TrimSpace(got) != "OK "+fixtureBits(t, "testdata/wire/probebits.bits") {
		t.Fatalf("probebits: %q", got)
	}
}

// TestPacketEnd proves the reader's end rule against the packet-end corpus:
// exact.bin accepts, padding.bin and trailing.bin refuse.
func TestPacketEnd(t *testing.T) {
	prog := `
import { BitReader, Refused } from "./runtime.mjs";
function verdict(hex) {
  const data = new Uint8Array(hex.match(/../g).map((h) => parseInt(h, 16)));
  try {
    const r = new BitReader(data, data.length);
    const value = r.getBits(3);
    const bits = r.bitsRead;
    r.end();
    return "OK " + value + " " + bits;
  } catch (e) {
    if (e instanceof Refused) return "REFUSED " + e.reason;
    throw e;
  }
}
console.log(verdict(process.argv[2]));
console.log(verdict(process.argv[3]));
console.log(verdict(process.argv[4]));
`
	got := js2run(t, map[string]string{"end.mjs": prog}, "end.mjs",
		fixtureHex(t, "testdata/wire/packet-end/exact.bin"),
		fixtureHex(t, "testdata/wire/packet-end/padding.bin"),
		fixtureHex(t, "testdata/wire/packet-end/trailing.bin"))
	lines := strings.Split(strings.TrimSpace(got), "\n")
	if len(lines) != 3 {
		t.Fatalf("packet-end: want 3 lines, got %q", got)
	}
	if !strings.HasPrefix(lines[0], "OK 3 3") {
		t.Fatalf("exact.bin: want accepted 3/3, got %q", lines[0])
	}
	if !strings.HasPrefix(lines[1], "REFUSED") {
		t.Fatalf("padding.bin: want refused, got %q", lines[1])
	}
	if !strings.HasPrefix(lines[2], "REFUSED") {
		t.Fatalf("trailing.bin: want refused, got %q", lines[2])
	}
}

// TestLeb128Canonical proves canonical unsigned LEB128: overflow, non-minimal
// and truncated encodings all refuse, and the extremes round-trip.
func TestLeb128Canonical(t *testing.T) {
	prog := `
import { decodeUlebAt, encodeUleb, Refused, InvalidValue } from "./runtime.mjs";
function refuse(bytes, why) {
  try { decodeUlebAt(new Uint8Array(bytes), 0); throw new Error("expected refusal: " + why); }
  catch (e) { if (!(e instanceof Refused)) throw e; }
}
if (decodeUlebAt(new Uint8Array([0x00]), 0).value !== 0n) throw new Error("zero");
if (decodeUlebAt(new Uint8Array([0x7f]), 0).value !== 127n) throw new Error("127");
if (decodeUlebAt(new Uint8Array([0x80, 0x01]), 0).value !== 128n) throw new Error("128");
const max = (1n << 64n) - 1n;
if (decodeUlebAt(new Uint8Array(encodeUleb(max)), 0).value !== max) throw new Error("max");
refuse([0x80, 0x00], "non-minimal zero");
refuse([0xff, 0x00], "non-minimal 127");
refuse([0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x02], "overflow tenth byte");
refuse([0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x01], "overflow eleven bytes");
refuse([0x80], "truncated");
try { encodeUleb(1n << 64n); throw new Error("expected encode overflow"); }
catch (e) { if (!(e instanceof InvalidValue)) throw e; }
console.log("OK");
`
	got := js2run(t, map[string]string{"leb.mjs": prog}, "leb.mjs")
	if strings.TrimSpace(got) != "OK" {
		t.Fatalf("leb128: %q", got)
	}
}

// TestUtf8AndScalars proves strict UTF-8 (lone surrogates, overlong, truncated
// and 0xFE/0xFF all refuse), and the finite-float and fnv1a64 helpers.
func TestUtf8AndScalars(t *testing.T) {
	prog := `
import { wellFormedUtf8, hasZeroByte, isFiniteF32, isFiniteF64, fnv1a64 } from "./runtime.mjs";
function bad(bytes) { if (wellFormedUtf8(bytes, 0, bytes.length)) throw new Error("expected malformed"); }
function good(bytes) { if (!wellFormedUtf8(bytes, 0, bytes.length)) throw new Error("expected well-formed"); }
good(new Uint8Array([0x68, 0x65, 0x6c, 0x6c, 0x6f]));
good(new Uint8Array([0xe2, 0x82, 0xac]));
bad(new Uint8Array([0xed, 0xa0, 0x80])); // lone surrogate U+D800
bad(new Uint8Array([0xed, 0xbf, 0xbf])); // lone surrogate U+DFFF
bad(new Uint8Array([0xc0, 0xaf])); // overlong 2-byte
bad(new Uint8Array([0xe2, 0x82])); // truncated 3-byte
bad(new Uint8Array([0x80])); // bare continuation
bad(new Uint8Array([0xfe]));
bad(new Uint8Array([0xff]));
if (!hasZeroByte(new Uint8Array([0x41, 0x00]), 0, 2)) throw new Error("zero byte");
if (hasZeroByte(new Uint8Array([0x41]), 0, 1)) throw new Error("no zero byte");
if (isFiniteF32(0x7f800000)) throw new Error("f32 inf");
if (isFiniteF32(0x7fc00000)) throw new Error("f32 nan");
if (!isFiniteF32(0x3f800000)) throw new Error("f32 one");
if (isFiniteF64(0x7ff0000000000000n)) throw new Error("f64 inf");
if (!isFiniteF64(0x3ff0000000000000n)) throw new Error("f64 one");
if (fnv1a64("") !== 0xcbf29ce484222325n) throw new Error("fnv empty");
if (fnv1a64("a") !== 0xaf63dc4c8601ec8cn) throw new Error("fnv a");
console.log("OK");
`
	got := js2run(t, map[string]string{"utf8.mjs": prog}, "utf8.mjs")
	if strings.TrimSpace(got) != "OK" {
		t.Fatalf("utf8: %q", got)
	}
}

// TestPacketEmitRoundTrip emits an empty packet and a bool + uint8..uint64
// scalar packet, then round-trips both through node.
func TestPacketEmitRoundTrip(t *testing.T) {
	empty := &ir.Struct{Name: "Empty"}
	scalar := &ir.Struct{Name: "Scalar", Fields: []*ir.Field{
		{Name: "flag", Type: ir.FieldType{Kind: ir.TBool}},
		{Name: "a", Type: ir.FieldType{Kind: ir.TInt, Width: 8}},
		{Name: "b", Type: ir.FieldType{Kind: ir.TInt, Width: 16}},
		{Name: "c", Type: ir.FieldType{Kind: ir.TInt, Width: 32}},
		{Name: "d", Type: ir.FieldType{Kind: ir.TInt, Width: 64}},
	}}
	u := &ir.Unit{
		Package:    "foundation",
		ProtocolId: 0x11,
		Files:      []*ir.File{{Base: "Scalar", Path: "Scalar.schema", Decls: []ir.Decl{empty, scalar}}},
		Structs:    map[string]*ir.Struct{"Empty": empty, "Scalar": scalar},
		DeclFile:   map[string]string{"Empty": "Scalar", "Scalar": "Scalar"},
	}
	files, err := Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	stage := map[string]string{}
	for name, data := range files {
		stage[name] = string(data)
	}
	prog := `
import { EmptyWrite, EmptyRead, ScalarWrite, ScalarRead } from "./Scalar.mjs";
const eb = EmptyWrite({});
if (eb.length !== 0) throw new Error("empty write length " + eb.length);
const er = EmptyRead(eb);
if (er.bits !== 0) throw new Error("empty bits " + er.bits);
if (Object.keys(er.value).length !== 0) throw new Error("empty value");
const v = { flag: true, a: 255, b: 65535, c: 4294967295, d: 0x0102030405060708n };
const sb = ScalarWrite(v);
const sr = ScalarRead(sb);
if (sr.value.flag !== true) throw new Error("flag");
if (sr.value.a !== 255) throw new Error("a");
if (sr.value.b !== 65535) throw new Error("b");
if (sr.value.c !== 4294967295) throw new Error("c");
if (sr.value.d !== 0x0102030405060708n) throw new Error("d");
console.log("OK " + sb.length);
`
	stage["drive.mjs"] = prog
	got := js2run(t, stage, "drive.mjs")
	if strings.TrimSpace(got) != "OK 16" {
		t.Fatalf("packet emit: %q", got)
	}
}

// TestTableEmitRoundTrip emits an empty form-1 table and a scalar form-1
// table, then round-trips both through node.
func TestTableEmitRoundTrip(t *testing.T) {
	empty := &ir.Struct{Name: "EmptyTable", IsTable: true}
	scalar := &ir.Struct{Name: "ScalarTable", IsTable: true, Fields: []*ir.Field{
		{Name: "flag", Type: ir.FieldType{Kind: ir.TBool}},
		{Name: "a", Type: ir.FieldType{Kind: ir.TInt, Width: 8}},
		{Name: "d", Type: ir.FieldType{Kind: ir.TInt, Width: 64}},
	}}
	u := &ir.Unit{
		Package:    "foundation",
		ProtocolId: 0x11,
		Files:      []*ir.File{{Base: "Tables", Path: "Tables.schema", Tables: []*ir.Struct{empty, scalar}}},
		Tables:     map[string]*ir.Struct{"EmptyTable": empty, "ScalarTable": scalar},
	}
	files, err := Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	stage := map[string]string{}
	for name, data := range files {
		stage[name] = string(data)
	}
	prog := `
import { EmptyTableSave, EmptyTableLoad, ScalarTableSave, ScalarTableLoad } from "./Tables.mjs";
import { LoadReport } from "./runtime.mjs";
const report = new LoadReport();
const bytes = EmptyTableSave({});
const expect = [1, 0, 0, 0, 0, 0, 0, 0, 0, 0];
if (bytes.length !== expect.length) throw new Error("empty length " + bytes.length);
for (let i = 0; i < expect.length; i++) if (bytes[i] !== expect[i]) throw new Error("empty byte " + i);
const ev = EmptyTableLoad(bytes, report);
if (ev === null) throw new Error("empty load null: " + report.reason);
if (report.refused) throw new Error("empty report refused");
if (Object.keys(ev).length !== 0) throw new Error("empty value");
const v = { flag: true, a: 7, d: 0x0102030405060708n };
const sb = ScalarTableSave(v);
const report2 = new LoadReport();
const out = ScalarTableLoad(sb, report2);
if (out === null) throw new Error("scalar load null: " + report2.reason);
if (out.flag !== true || out.a !== 7 || out.d !== 0x0102030405060708n) throw new Error("scalar value");
console.log("OK " + sb.length);
`
	stage["drive.mjs"] = prog
	got := js2run(t, stage, "drive.mjs")
	if strings.TrimSpace(got) != "OK 50" {
		t.Fatalf("table emit: %q", got)
	}
}

// TestForm3Header proves the fixed-form (form 3) frame core: the header's
// form byte, reserved bytes and layout length are validated by direction and
// by name, in the fixed reader's order.
func TestForm3Header(t *testing.T) {
	prog := `
import { readForm3Header, Refused } from "./runtime.mjs";
function refuse(bytes, reason) {
  try { readForm3Header(new Uint8Array(bytes)); throw new Error("expected refusal: " + reason); }
  catch (e) { if (!(e instanceof Refused)) throw e; if (e.reason !== reason) throw new Error("reason " + e.reason + " want " + reason); }
}
const header = [3, 0, 0, 0, 0, 0, 0, 0, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 4, 0, 0, 0, 0, 0, 0, 0];
const h = readForm3Header(new Uint8Array(header));
if (h.hash !== 0x0807060504030201n) throw new Error("hash " + h.hash);
if (h.layoutLength !== 4) throw new Error("layout length");
refuse([], "truncated");
refuse([1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0], "previous_form");
refuse([2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0], "message_form_as_file");
refuse([4, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0], "newer_form");
refuse([3, 0, 0, 0, 0, 0, 0], "truncated");
refuse([3, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0], "reserved_not_zero");
refuse([3, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 4, 0, 0, 0], "layout_malformed");
console.log("OK");
`
	got := js2run(t, map[string]string{"form3.mjs": prog}, "form3.mjs")
	if strings.TrimSpace(got) != "OK" {
		t.Fatalf("form3 header: %q", got)
	}
}

// TestNegativeControlNonzeroPadding proves the nonzero-tail-padding refusal is
// load-bearing: a runtime whose end() no longer refuses nonzero padding
// accepts padding.bin, which the unmutated runtime refuses.
func TestNegativeControlNonzeroPadding(t *testing.T) {
	mutated := strings.Replace(string(RuntimeSource()),
		`if (this.getBits(remaining) !== 0) throw new Refused("nonzero tail padding");`,
		`// nonzero tail padding mutated away for the negative control`, 1)
	if mutated == string(RuntimeSource()) {
		t.Fatal("mutation did not apply")
	}
	prog := `
import { BitReader, Refused } from "./runtime.mjs";
const data = new Uint8Array(process.argv[2].match(/../g).map((h) => parseInt(h, 16)));
try {
  const r = new BitReader(data, data.length);
  const value = r.getBits(3);
  r.end();
  console.log("ACCEPTED " + value);
} catch (e) {
  if (e instanceof Refused) console.log("REFUSED");
  else throw e;
}
`
	got := runNode(t, map[string]string{"runtime.mjs": mutated, "drive.mjs": prog}, "drive.mjs",
		fixtureHex(t, "testdata/wire/packet-end/padding.bin"))
	if !strings.Contains(got, "ACCEPTED") {
		t.Fatalf("negative control: padding.bin should be accepted under the mutation, got %q", got)
	}
}
