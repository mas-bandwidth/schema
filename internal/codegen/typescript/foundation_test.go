package typescript

import (
	"encoding/hex"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/internal/slowtest"
	"github.com/mas-bandwidth/schema/v3/ir"
)

// foundationUnit is the one unit the foundation oracle proves against: the
// ProbeBits and End packet shapes whose goldens live in testdata/wire, a
// scalar packet exercising bool, bare uint8..uint64, const, reserved and
// align, and a Form-1 table shell for the empty round-trip.
func foundationUnit() *ir.Unit {
	uintT := func(name string, width int) *ir.Field {
		return &ir.Field{Name: name, Type: ir.FieldType{Kind: ir.TInt, Width: width}}
	}
	fullRange := func(f *ir.Field, max *big.Int) *ir.Field {
		f.HasIntRange = true
		f.IntMin = new(big.Int)
		f.IntMax = max
		return f
	}

	small := &ir.Field{Name: "small", Type: ir.FieldType{Kind: ir.TBits, Width: 9}}
	boundary := &ir.Field{Name: "boundary", Type: ir.FieldType{Kind: ir.TBits, Width: 33}}
	wide := &ir.Field{Name: "wide", Type: ir.FieldType{Kind: ir.TBits, Width: 64}}
	sensor := fullRange(uintT("sensor", 32), new(big.Int).SetUint64(0xFFFFFFFF))
	nonce := fullRange(uintT("nonce", 64), new(big.Int).SetUint64(0xFFFFFFFFFFFFFFFF))
	probeBits := &ir.Struct{
		Name:   "ProbeBits",
		Fields: []*ir.Field{small, boundary, wide, sensor, nonce},
		Items: []ir.Item{
			&ir.FieldItem{F: small},
			&ir.FieldItem{F: boundary},
			&ir.FieldItem{F: wide},
			&ir.FieldItem{F: sensor},
			&ir.FieldItem{F: nonce},
		},
	}

	endValue := &ir.Field{Name: "value", Type: ir.FieldType{Kind: ir.TInt, Width: 8}, HasIntRange: true, IntMin: new(big.Int), IntMax: big.NewInt(5)}
	end := &ir.Struct{
		Name:   "End",
		Fields: []*ir.Field{endValue},
		Items:  []ir.Item{&ir.FieldItem{F: endValue}},
	}

	flag := &ir.Field{Name: "flag", Type: ir.FieldType{Kind: ir.TBool}}
	a := uintT("a", 8)
	b := uintT("b", 16)
	c := uintT("c", 32)
	d := uintT("d", 64)
	e := uintT("e", 8)
	scalar := &ir.Struct{
		Name:   "Scalar",
		Fields: []*ir.Field{flag, a, b, c, d, e},
		Items: []ir.Item{
			&ir.FieldItem{F: flag},
			&ir.FieldItem{F: a},
			&ir.FieldItem{F: b},
			&ir.FieldItem{F: c},
			&ir.FieldItem{F: d},
			&ir.ConstItem{Value: big.NewInt(0xAB), Bits: 8},
			&ir.ReservedItem{Bits: 3},
			&ir.AlignItem{},
			&ir.FieldItem{F: e},
		},
	}

	fleetActive := &ir.Field{Name: "active", Type: ir.FieldType{Kind: ir.TBool}}
	fleetHp := uintT("hp", 32)
	fleetScore := &ir.Field{Name: "score", Type: ir.FieldType{Kind: ir.TInt, Width: 64, Signed: true}}
	fleet := &ir.Struct{
		Name:    "Fleet",
		IsTable: true,
		Fields:  []*ir.Field{fleetActive, fleetHp, fleetScore},
	}
	empty := &ir.Struct{
		Name:    "Empty",
		IsTable: true,
	}

	return &ir.Unit{
		Package:    "foundation",
		ProtocolId: 0x0123456789ABCDEF,
		Files: []*ir.File{{
			Base:   "Wire",
			Decls:  []ir.Decl{probeBits, end, scalar},
			Tables: []*ir.Struct{fleet, empty},
		}},
		Structs:  map[string]*ir.Struct{"ProbeBits": probeBits, "End": end, "Scalar": scalar},
		Tables:   map[string]*ir.Struct{"Fleet": fleet, "Empty": empty},
		Enums:    map[string]*ir.Enum{},
		Flags:    map[string]*ir.Flags{},
		Unions:   map[string]*ir.Union{},
		Consts:   map[string]*ir.Const{},
		DeclFile: map[string]string{},
	}
}

func wireGolden(t *testing.T, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "wire", rel))
	if err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}

const tsconfigJSON = `{
  "compilerOptions": {
    "target": "es2022",
    "lib": ["es2022"],
    "module": "esnext",
    "moduleResolution": "bundler",
    "allowImportingTsExtensions": true,
    "strict": true,
    "noEmit": true,
    "types": []
  },
  "include": ["*.ts", "runtime/*.ts"],
  "exclude": ["*.test.ts"]
}
`

func oracleTestFile(t *testing.T) string {
	t.Helper()
	probeBitsHex := wireGolden(t, "probebits.bin")
	return `import { test } from "node:test";
import assert from "node:assert/strict";
import {
  WriteProbeBits, ReadProbeBits,
  WriteEnd, ReadEnd,
  WriteScalar, ReadScalar,
  WriteEmpty, ReadEmpty, WriteFleet, ReadFleet,
  ProbeBits, End, Scalar, Empty, Fleet,
} from "./Wire.ts";
import { SchemaRefused, readUleb128, validateUtf8 } from "./runtime/runtime.ts";

function hex(s: string): Uint8Array {
  const bytes = new Uint8Array(s.length / 2);
  for (let i = 0; i < s.length; i += 2) {
    bytes[i / 2] = parseInt(s.substring(i, i + 2), 16);
  }
  return bytes;
}

const refused = (e: unknown): boolean => e instanceof SchemaRefused;

test("probebits: the golden reads at 202 bits and writes back byte-identical", () => {
  const golden = hex("` + probeBitsHex + `");
  const r = ReadProbeBits(golden);
  assert.strictEqual(r.bits, 202);
  const out = WriteProbeBits(r.value);
  assert.strictEqual(out.length, golden.length);
  for (let i = 0; i < golden.length; i++) {
    assert.strictEqual(out[i], golden[i], "byte " + i);
  }
});

test("packet-end: the exact byte reads at 3 bits", () => {
  const r = ReadEnd(hex("03"));
  assert.strictEqual(r.bits, 3);
  assert.strictEqual(r.value.value, 3);
  assert.deepEqual(Array.from(WriteEnd(r.value)), [3]);
});

test("packet-end: nonzero padding refused", () => {
  assert.throws(() => ReadEnd(hex("fb")), (e: unknown) => {
    return e instanceof SchemaRefused && e.reason === "nonzero_padding";
  });
});

test("packet-end: a trailing byte refused", () => {
  assert.throws(() => ReadEnd(hex("03ff")), (e: unknown) => {
    return e instanceof SchemaRefused && e.reason === "trailing_byte";
  });
});

test("LEB128: canonical encodings read, non-canonical and overflow refused", () => {
  const read = (bytes: number[]): bigint => readUleb128(Uint8Array.from(bytes), { index: 0 });
  assert.strictEqual(read([0x00]), 0n);
  assert.strictEqual(read([0x7f]), 127n);
  assert.strictEqual(read([0x80, 0x01]), 128n);
  assert.throws(() => read([0x80, 0x00]), (e: unknown) => {
    return e instanceof SchemaRefused && e.reason === "non_canonical_leb128";
  });
  assert.throws(() => read([0x81, 0x00]), (e: unknown) => {
    return e instanceof SchemaRefused && e.reason === "non_canonical_leb128";
  });
  assert.throws(() => read([0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x02]), (e: unknown) => {
    return e instanceof SchemaRefused && e.reason === "leb128_overflow";
  });
  assert.throws(() => read([0x80]), (e: unknown) => {
    return e instanceof SchemaRefused && e.reason === "truncated_leb128";
  });
});

test("UTF-8: a lone surrogate is refused", () => {
  assert.throws(() => validateUtf8(Uint8Array.from([0xed, 0xa0, 0x80])), (e: unknown) => {
    return e instanceof SchemaRefused && e.reason === "lone_surrogate";
  });
  assert.doesNotThrow(() => validateUtf8(Uint8Array.from([0x41, 0x42, 0x43])));
});

test("scalar packet round-trips bool, uints, const, reserved and align", () => {
  const v = new Scalar();
  v.flag = true;
  v.a = 200;
  v.b = 40000;
  v.c = 3000000000;
  v.d = 0x1122334455667788n;
  v.e = 250;
  const out = WriteScalar(v);
  const back = ReadScalar(out).value;
  assert.strictEqual(back.flag, true);
  assert.strictEqual(back.a, 200);
  assert.strictEqual(back.b, 40000);
  assert.strictEqual(back.c, 3000000000);
  assert.strictEqual(back.d, 0x1122334455667788n);
  assert.strictEqual(back.e, 250);
});

test("the scalar packet refuses an out-of-width bare uint on write", () => {
  const v = new Scalar();
  v.a = 256;
  assert.throws(() => WriteScalar(v), (e: unknown) => {
    return (e as { name?: string }).name === "SchemaInvalidValue";
  });
});

test("empty Form-1 table round-trips to its canonical bytes", () => {
  const bytes = WriteEmpty(new Empty());
  const expected = Uint8Array.from([1, 0, 0, 0, 0, 0, 0, 0, 0, 0]);
  assert.deepEqual(Array.from(bytes), Array.from(expected));
  assert.ok(ReadEmpty(bytes) instanceof Empty);
});

test("Form-1 table shell round-trips bool and bare scalar slots", () => {
  const v = new Fleet();
  v.active = true;
  v.hp = 123456;
  v.score = -42n;
  const back = ReadFleet(WriteFleet(v));
  assert.strictEqual(back.active, true);
  assert.strictEqual(back.hp, 123456);
  assert.strictEqual(back.score, -42n);
});

test("the packet end oracle still refuses a padding byte", () => {
  // the negative control mutates the runtime's end() padding check; this is
  // the same assertion it turns red
  assert.throws(() => ReadEnd(hex("fb")), refused);
});
`
}

// stage writes the generated modules, the runtime, a tsconfig and the oracle
// test into dir, returning the runtime file's path so the negative control can
// target it.
func stage(t *testing.T, dir, runtimeSrc string) {
	t.Helper()
	files, err := Generate(foundationUnit())
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range files {
		if name == "runtime/runtime.ts" {
			continue
		}
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.MkdirAll(filepath.Join(dir, "runtime"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "runtime", "runtime.ts"), []byte(runtimeSrc), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tsconfig.json"), []byte(tsconfigJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "foundation.test.ts"), []byte(oracleTestFile(t)), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestFoundationOracle(t *testing.T) {
	node := slowtest.Program(t, "node", "NODE", "SCHEMA_REQUIRE_NODE")
	dir := t.TempDir()
	stage(t, dir, runtimeSource)

	if tsc, err := exec.LookPath("tsc"); err == nil {
		cmd := exec.Command(tsc, "--noEmit")
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("tsc --noEmit failed: %v\n%s", err, out)
		}
	}

	cmd := exec.Command(node, "--test")
	cmd.Dir = dir
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node --test failed: %v\n%s", err, out)
	}
}

// TestFoundationPaddingNegativeControl mutates the runtime's end() nonzero
// padding check and requires the oracle to go red: without that one check the
// padding.bin packet decodes, and no other oracle test turns red first.
func TestFoundationPaddingNegativeControl(t *testing.T) {
	node := slowtest.Program(t, "node", "NODE", "SCHEMA_REQUIRE_NODE")
	const check = "if (trailing !== 0)"
	sabotaged := strings.Replace(runtimeSource, check, "if (false)", 1)
	if sabotaged == runtimeSource {
		t.Fatal("the negative control did not find the end() padding check in the runtime")
	}
	dir := t.TempDir()
	stage(t, dir, sabotaged)

	cmd := exec.Command(node, "--test")
	cmd.Dir = dir
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("the sabotaged runtime still passed the oracle; the nonzero-padding refusal is not load-bearing:\n%s", out)
	}
	if !strings.Contains(string(out), "padding") {
		t.Fatalf("the oracle went red for the wrong reason (want the padding refusal):\n%s", out)
	}
}
