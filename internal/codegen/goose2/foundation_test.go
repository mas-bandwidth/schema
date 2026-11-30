//go:build schema_leg_goose2

// The foundation oracle suite: proves the goose2 runtime and emitter against
// the packet and table wire fixtures (PACKET-WIRE-ALGORITHM.md §6), in a fresh
// t.TempDir(), through the real goose v2026.2 compiler.
package goose2_test

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mas-bandwidth/schema/v3/compiler"
	"github.com/mas-bandwidth/schema/v3/internal/codegen/goose2"
)

// goose2run writes files (plus the goose2 runtime) into a fresh dir and
// compiles+executes main with goose, returning stdout. It never skips.
func goose2run(t *testing.T, files map[string][]byte, main string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "goose2.goose"), []byte(goose2.Runtime()), 0o644); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, gooseBinary(t), main)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			t.Fatalf("goose %s timed out after 60s", main)
		}
		t.Fatalf("goose %s failed: %v\nstderr:\n%s", main, err, stderr.String())
	}
	return stdout.String()
}

func gooseBinary(t *testing.T) string {
	t.Helper()
	if p := os.Getenv("GOOSE"); p != "" {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	if p, err := exec.LookPath("goose"); err == nil {
		return p
	}
	for _, p := range []string{
		"/home/nova/sdk/goose-v2026.2/goose",
		"/opt/nova/sdk/goose-v2026.2/goose",
	} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	t.Fatal("goose compiler not found: set GOOSE or add it to PATH")
	return ""
}

// emit compiles schemaText (a .schema file named base) and returns the emitted
// goose sources for it, keyed by file name.
func emit(t *testing.T, base, schemaText string) map[string][]byte {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, base+".schema")
	if err := os.WriteFile(path, []byte(schemaText), 0o644); err != nil {
		t.Fatal(err)
	}
	c := compiler.New()
	u, err := c.Load([]string{path})
	if err != nil {
		t.Fatalf("compiling %s.schema: %v", base, err)
	}
	files, err := goose2.Generate(u)
	if err != nil {
		t.Fatalf("generating goose2 for %s.schema: %v", base, err)
	}
	return files
}

// fixture returns the bytes of a repo testdata fixture.
func fixture(t *testing.T, repoRel string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("../../../testdata", repoRel))
	if err != nil {
		t.Fatalf("reading testdata/%s: %v", repoRel, err)
	}
	return data
}

// runEmitted runs driver with the emitted files (and any fixtures) via goose.
func runEmitted(t *testing.T, emitted map[string][]byte, driver string, fixtures map[string][]byte) string {
	t.Helper()
	files := map[string][]byte{"driver.goose": []byte(driver)}
	for name, content := range emitted {
		files[name] = content
	}
	for name, content := range fixtures {
		files[name] = content
	}
	return goose2run(t, files, "driver.goose")
}

func mustContain(t *testing.T, got, want string) {
	t.Helper()
	if !strings.Contains(got, want) {
		t.Fatalf("output missing %q:\n%s", want, got)
	}
}

func TestPacketEndConformance(t *testing.T) {
	files := emit(t, "End", "package packetend\n\ntype End\n{\n    value uint8 | max = 5\n}\n")
	driver := `import goose2;
import End;

fn main() {
    let exact: const u8[:] = embed_file("exact.bin");
    let r = goose2::bit_reader(exact);
    let v, bits, ok = packetend::end_read(r);
    print("exact ", v.value, " ", bits, " ", ok);
    var w = goose2::bit_writer();
    packetend::end_write(w, v);
    goose2::flush(w);
    let got = goose2::writer_finish(w);
    print("roundtrip ", goose2::bytes_equal(got[..], exact));

    let padbin: const u8[:] = embed_file("padding.bin");
    let rp = goose2::bit_reader(padbin);
    let vp, bp, okp = packetend::end_read(rp);
    print("padding ", vp.value, " ", bp, " ", okp);

    let tr: const u8[:] = embed_file("trailing.bin");
    let rt = goose2::bit_reader(tr);
    let vt, bt, okt = packetend::end_read(rt);
    print("trailing ", vt.value, " ", bt, " ", okt);
}
`
	out := runEmitted(t, files, driver, map[string][]byte{
		"exact.bin":    fixture(t, "wire/packet-end/exact.bin"),
		"padding.bin":  fixture(t, "wire/packet-end/padding.bin"),
		"trailing.bin": fixture(t, "wire/packet-end/trailing.bin"),
	})
	mustContain(t, out, "exact 3 3 true")
	mustContain(t, out, "roundtrip true")
	mustContain(t, out, "padding 3 3 false")
	mustContain(t, out, "trailing 3 3 false")
}

func TestProbeBitsGolden(t *testing.T) {
	files := emit(t, "ProbeBits", `package probe

type ProbeBits
{
    small    bits(9)
    boundary bits(33)
    wide     bits(64)
    sensor   uint32   | min = 0, max = 4294967295
    nonce    uint64   | min = 0, max = 18446744073709551615
}
`)
	driver := `import goose2;
import ProbeBits;

fn main() {
    let data: const u8[:] = embed_file("probebits.bin");
    let r = goose2::bit_reader(data);
    let v, bits, ok = probe::probe_bits_read(r);
    print("read ", ok, " ", bits, " ", v.small, " ", v.boundary, " ", v.wide, " ", v.sensor, " ", v.nonce);
    var w = goose2::bit_writer();
    probe::probe_bits_write(w, v);
    goose2::flush(w);
    let got = goose2::writer_finish(w);
    print("roundtrip ", goose2::bytes_equal(got[..], data));
}
`
	out := runEmitted(t, files, driver, map[string][]byte{
		"probebits.bin": fixture(t, "wire/probebits.bin"),
	})
	mustContain(t, out, "read true 202 ")
	mustContain(t, out, "roundtrip true")
}

func TestLEB128Refusals(t *testing.T) {
	driver := `import goose2;

fn main() {
    var ok_single: u8[] = [0x00];
    var ok_one: u8[] = [0x01];
    var ok_624485: u8[] = [0xe5, 0x8e, 0x26];
    var nonminimal: u8[] = [0x80, 0x00];
    var nonminimal2: u8[] = [0x81, 0x00];
    var overflow: u8[] = [0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0x03];
    var truncated: u8[] = [0x80];

    let v0, n0, o0 = goose2::leb128_decode(ok_single[..], 0);
    let v1, n1, o1 = goose2::leb128_decode(ok_one[..], 0);
    let v2, n2, o2 = goose2::leb128_decode(ok_624485[..], 0);
    let v3, n3, o3 = goose2::leb128_decode(nonminimal[..], 0);
    let v4, n4, o4 = goose2::leb128_decode(nonminimal2[..], 0);
    let v5, n5, o5 = goose2::leb128_decode(overflow[..], 0);
    let v6, n6, o6 = goose2::leb128_decode(truncated[..], 0);

    print("ok ", o0, " ", v0, " ", n0, " | ", o1, " ", v1, " ", n1, " | ", o2, " ", v2, " ", n2);
    print("refuse ", o3, " ", o4, " ", o5, " ", o6);
}
`
	out := goose2run(t, map[string][]byte{"driver.goose": []byte(driver)}, "driver.goose")
	mustContain(t, out, "ok true 0 1 | true 1 1 | true 624485 3")
	mustContain(t, out, "refuse false false false false")
}

func TestUTF8SurrogateRefusal(t *testing.T) {
	driver := `import goose2;

fn main() {
    var lone: u8[] = [0xed, 0xa0, 0x80];
    var high: u8[] = [0xed, 0xbf, 0xbf];
    var overlong: u8[] = [0xc0, 0x80];
    var fe: u8[] = [0xfe];
    var valid2: u8[] = [0xc2, 0xa2];
    var valid3: u8[] = [0xe2, 0x82, 0xac];
    var valid4: u8[] = [0xf0, 0x9f, 0x98, 0x80];
    print("lone ", goose2::utf8_valid(lone[..]));
    print("high ", goose2::utf8_valid(high[..]));
    print("overlong ", goose2::utf8_valid(overlong[..]));
    print("fe ", goose2::utf8_valid(fe[..]));
    print("valid ", goose2::utf8_valid(valid2[..]), " ", goose2::utf8_valid(valid3[..]), " ", goose2::utf8_valid(valid4[..]), " ", goose2::utf8_valid("hello"));
}
`
	out := goose2run(t, map[string][]byte{"driver.goose": []byte(driver)}, "driver.goose")
	mustContain(t, out, "lone false")
	mustContain(t, out, "high false")
	mustContain(t, out, "overlong false")
	mustContain(t, out, "fe false")
	mustContain(t, out, "valid true true true true")
}

func TestPacketRoundTrip(t *testing.T) {
	files := emit(t, "Shapes", `package shapes

type Empty
{
}

type Scalar
{
    flag bool
    a uint8
    b uint16
    c uint32
    d uint64
}
`)
	driver := `import goose2;
import Shapes;

fn main() {
    var w0 = goose2::bit_writer();
    let e = shapes::Empty { };
    shapes::empty_write(w0, e);
    goose2::flush(w0);
    let got0 = goose2::writer_finish(w0);
    print("empty ", got0.len);
    let r0 = goose2::bit_reader(got0[..]);
    let e2, b0, ok0 = shapes::empty_read(r0);
    print("empty_read ", b0, " ", ok0);

    var v = shapes::Scalar { flag: true, a: 200, b: 50000, c: 4000000000, d: 17000000000000000000 };
    var w = goose2::bit_writer();
    shapes::scalar_write(w, v);
    goose2::flush(w);
    let got = goose2::writer_finish(w);
    let r = goose2::bit_reader(got[..]);
    let v2, bits, ok = shapes::scalar_read(r);
    print("scalar ", ok, " ", bits, " ", v2.flag, " ", v2.a, " ", v2.b, " ", v2.c, " ", v2.d);
}
`
	out := runEmitted(t, files, driver, nil)
	mustContain(t, out, "empty 0")
	mustContain(t, out, "empty_read 0 true")
	mustContain(t, out, "scalar true 121 true 200 50000 4000000000 17000000000000000000")
}

func TestVariableTableRoundTrip(t *testing.T) {
	files := emit(t, "Tables", `package tables

table Empty
{
}

table Config
{
    flag bool
    count uint32
}
`)
	driver := `import goose2;
import Tables;

fn main() {
    var e = tables::Empty { };
    let saved0 = tables::empty_save(e);
    print("empty_save ", saved0.len);
    var hex0: u8[>..] = [];
    for &b in saved0 { goose2::format_hex(hex0, b); }
    print("empty_bytes ", hex0);
    let e2, rep0 = tables::empty_load(saved0[..]);
    print("empty_load ", rep0.refused);

    var v = tables::Config { flag: true, count: 123456789 };
    let saved = tables::config_save(v);
    var hex: u8[>..] = [];
    for &b in saved { goose2::format_hex(hex, b); }
    print("config_bytes ", hex);
    let v2, rep = tables::config_load(saved[..]);
    print("config_load ", rep.refused, " ", v2.flag, " ", v2.count);
    let resaved = tables::config_save(v2);
    print("config_roundtrip ", goose2::bytes_equal(saved[..], resaved[..]));

    var d = tables::Config { flag: false, count: 0 };
    let saved_d = tables::config_save(d);
    print("config_default ", saved_d.len);
}
`
	out := runEmitted(t, files, driver, nil)
	mustContain(t, out, "empty_save 10")
	mustContain(t, out, "empty_bytes 01000000000000000000")
	mustContain(t, out, "empty_load false")
	mustContain(t, out, "config_load false true 123456789")
	mustContain(t, out, "config_roundtrip true")
	mustContain(t, out, "config_default 10")
}

func TestFixedTableRoundTrip(t *testing.T) {
	files := emit(t, "Fixed", `package fixedform

fixed table Fix
{
    a uint32
    b bool
}
`)
	driver := `import goose2;
import Fixed;

fn main() {
    var v = fixedform::Fix { a: 305419896, b: true };
    let saved = fixedform::fix_fixed_save(v);
    var hex: u8[>..] = [];
    for &b in saved { goose2::format_hex(hex, b); }
    print("fixed_save ", saved.len, " ", hex);
    let v2, rep = fixedform::fix_fixed_load(saved[..]);
    print("fixed_load ", rep.refused, " ", v2.a, " ", v2.b);
    let resaved = fixedform::fix_fixed_save(v2);
    print("fixed_roundtrip ", goose2::bytes_equal(saved[..], resaved[..]));

    var form1: u8[] = [1, 0, 0, 0, 0, 0, 0, 0, 0, 0];
    let v3, rep3 = fixedform::fix_fixed_load(form1[..]);
    print("fixed_previous ", rep3.refused);
}
`
	out := runEmitted(t, files, driver, nil)
	mustContain(t, out, "fixed_save 88 ")
	mustContain(t, out, "fixed_load false 305419896 true")
	mustContain(t, out, "fixed_roundtrip true")
	mustContain(t, out, "fixed_previous true")
}

func TestNegativeControlPadding(t *testing.T) {
	files := emit(t, "End", "package packetend\n\ntype End\n{\n    value uint8 | max = 5\n}\n")
	driver := `import goose2;
import End;

fn main() {
    // exact.bin is 0x03 (value 3 in 3 bits). Setting the first unused bit
    // (bit 3) is a nonzero-padding mutation the reader must refuse.
    var mutated: u8[] = [0x03 | 0x08];
    let r = goose2::bit_reader(mutated[..]);
    let v, bits, ok = packetend::end_read(r);
    print("mutated ", v.value, " ", bits, " ", ok);

    var valid: u8[] = [0x03];
    let r2 = goose2::bit_reader(valid[..]);
    let v2, b2, ok2 = packetend::end_read(r2);
    print("valid ", v2.value, " ", b2, " ", ok2);
}
`
	out := runEmitted(t, files, driver, nil)
	mustContain(t, out, "mutated 3 3 false")
	mustContain(t, out, "valid 3 3 true")
}
