//go:build schema_leg_moo2

package moo2

import (
	"bytes"
	"context"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// mooBinary resolves the moo 1.3.0 interpreter, from PATH first, then $MOO,
// then $HOME/sdk/moo-v1.3.0/bin/moo — never moo-checked.
func mooBinary(t *testing.T) string {
	t.Helper()
	if p, err := exec.LookPath("moo"); err == nil {
		return p
	}
	if p := os.Getenv("MOO"); p != "" {
		return p
	}
	if home, err := os.UserHomeDir(); err == nil {
		p := filepath.Join(home, "sdk", "moo-v1.3.0", "bin", "moo")
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	t.Fatal("moo binary not found (PATH, $MOO, or $HOME/sdk/moo-v1.3.0/bin/moo)")
	return ""
}

// moo2run concatenates the runtime, the generated sources and the driver into
// one chunk in t.TempDir() and runs it under moo with a 60s timeout. It returns
// stdout, stderr and the exit code.
func moo2run(t *testing.T, generated []string, driver string) (string, string, int) {
	t.Helper()
	bin := mooBinary(t)
	parts := append([]string{runtimeSource}, generated...)
	parts = append(parts, driver)
	src := strings.Join(parts, "\n")
	path := filepath.Join(t.TempDir(), "main.moo")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, path)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("moo2run: %v", err)
		}
	}
	return out.String(), errb.String(), code
}

func mustPass(t *testing.T, generated []string, driver string) string {
	t.Helper()
	stdout, stderr, code := moo2run(t, generated, driver)
	if code != 0 {
		t.Fatalf("moo exited %d\nstdout:\n%s\nstderr:\n%s", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "PASS") {
		t.Fatalf("driver did not pass\nstdout:\n%s\nstderr:\n%s", stdout, stderr)
	}
	return stdout
}

// mooBytes renders b as a Moo double-quoted string with \xNN escapes.
func mooBytes(b []byte) string {
	var sb strings.Builder
	sb.WriteByte('"')
	for _, c := range b {
		fmt.Fprintf(&sb, "\\x%02x", c)
	}
	sb.WriteByte('"')
	return sb.String()
}

func readFixture(t *testing.T, rel string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", rel))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func generateOne(t *testing.T, u *ir.Unit) string {
	t.Helper()
	files, err := Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 generated file, got %d", len(files))
	}
	for _, c := range files {
		return string(c)
	}
	return ""
}

// probeBitsUnit is the ProbeBits shape behind testdata/wire/probebits.bin:
// bits at 9, 33 and 64, then full-range uint32 and uint64 (202 wire bits).
func probeBitsUnit() *ir.Unit {
	st := &ir.Struct{
		Name: "ProbeBits",
		Fields: []*ir.Field{
			{Name: "small", Type: ir.FieldType{Kind: ir.TBits, Width: 9}},
			{Name: "boundary", Type: ir.FieldType{Kind: ir.TBits, Width: 33}},
			{Name: "wide", Type: ir.FieldType{Kind: ir.TBits, Width: 64}},
			{Name: "sensor", Type: ir.FieldType{Kind: ir.TInt, Width: 32}, HasIntRange: true, IntMin: big.NewInt(0), IntMax: new(big.Int).SetUint64(0xffffffff)},
			{Name: "nonce", Type: ir.FieldType{Kind: ir.TInt, Width: 64}, HasIntRange: true, IntMin: big.NewInt(0), IntMax: new(big.Int).SetUint64(0xffffffffffffffff)},
		},
	}
	return &ir.Unit{Files: []*ir.File{{Base: "Probe", Decls: []ir.Decl{st}}}}
}

func TestProbeBitsRoundTrip(t *testing.T) {
	bin := readFixture(t, filepath.Join("testdata", "wire", "probebits.bin"))
	bitsFile := strings.TrimSpace(string(readFixture(t, filepath.Join("testdata", "wire", "probebits.bits"))))

	generated := []string{generateOne(t, probeBitsUnit())}
	driver := fmt.Sprintf(`local data = %s
local v, bits = Moo2.unpack_ProbeBits(data, #data)
local out = Moo2.pack_ProbeBits(v)
if out ~= data then error("round-trip mismatch") end
if bits ~= %s then error("bit count mismatch: " .. bits) end
print("bits=" .. bits)
print("PASS probebits")`, mooBytes(bin), bitsFile)

	stdout := mustPass(t, generated, driver)
	if !strings.Contains(stdout, "bits="+bitsFile) {
		t.Fatalf("expected bits=%s in:\n%s", bitsFile, stdout)
	}
}

func TestPacketEndVerdicts(t *testing.T) {
	exact := readFixture(t, filepath.Join("testdata", "wire", "packet-end", "exact.bin"))
	padding := readFixture(t, filepath.Join("testdata", "wire", "packet-end", "padding.bin"))
	trailing := readFixture(t, filepath.Join("testdata", "wire", "packet-end", "trailing.bin"))

	driver := fmt.Sprintf(`
local function verdict(data)
	local r = Moo2.reader_new(data, #data)
	local v = Moo2.get_bits(r, 3)
	Moo2.end_read(r)
	return "accepted", v
end
local ok, err = pcall(verdict, %s)
if not (ok and err == "accepted") then error("exact must be accepted") end
ok, err = pcall(verdict, %s)
if ok or err.reason ~= "padding" then error("padding must refuse as padding, got " .. tostring(ok) .. " " .. tostring(err and err.reason)) end
ok, err = pcall(verdict, %s)
if ok or err.reason ~= "trailing" then error("trailing must refuse as trailing") end
print("PASS packet-end")`, mooBytes(exact), mooBytes(padding), mooBytes(trailing))

	mustPass(t, nil, driver)
}

func TestLEB128Refusals(t *testing.T) {
	driver := `
local function roundtrip(lo, hi)
	local s = Moo2.uleb128_write(lo, hi)
	local rl, rh = Moo2.uleb128_read(s, 1)
	if rl ~= lo or rh ~= hi then error("leb128 round-trip mismatch") end
end
roundtrip(0, 0)
roundtrip(127, 0)
roundtrip(128, 0)
roundtrip(300, 0)
roundtrip(0, 1)
roundtrip(0, 0x80000000)
local function refused(s, want)
	local ok, err = pcall(function() Moo2.uleb128_read(s, 1) end)
	if ok or err.reason ~= want then error("expected " .. want .. ", got " .. tostring(ok) .. " " .. tostring(err and err.reason)) end
end
refused("\x80\x00", "leb128_nonminimal")
refused("\x80\x80\x80\x80\x80\x80\x80\x80\x80\x80", "leb128_overflow")
refused("\x80\x80\x80\x80\x80\x80\x80\x80\x80\x02", "leb128_overflow")
print("PASS leb128")`
	mustPass(t, nil, driver)
}

func TestUTF8Refusal(t *testing.T) {
	driver := `
if not Moo2.utf8_valid("hello", 1, 5) then error("hello must be valid") end
if not Moo2.utf8_valid("\xf0\x9f\x98\x80", 1, 4) then error("emoji must be valid") end
if Moo2.utf8_valid("\xed\xa0\x80", 1, 3) then error("lone surrogate must refuse") end
if Moo2.utf8_valid("\xc0\xaf", 1, 2) then error("overlong must refuse") end
if Moo2.utf8_valid("\xfe", 1, 1) then error("0xfe must refuse") end
if Moo2.utf8_valid("\xff", 1, 1) then error("0xff must refuse") end
print("PASS utf8")`
	mustPass(t, nil, driver)
}

func scalarsUnit() *ir.Unit {
	st := &ir.Struct{
		Name: "Scalars",
		Fields: []*ir.Field{
			{Name: "flag", Type: ir.FieldType{Kind: ir.TBool}},
			{Name: "a", Type: ir.FieldType{Kind: ir.TInt, Width: 8}},
			{Name: "b", Type: ir.FieldType{Kind: ir.TInt, Width: 16}},
			{Name: "c", Type: ir.FieldType{Kind: ir.TInt, Width: 32}},
			{Name: "d", Type: ir.FieldType{Kind: ir.TInt, Width: 64}},
		},
	}
	empty := &ir.Struct{Name: "Heartbeat", Fields: nil}
	return &ir.Unit{Files: []*ir.File{{Base: "Scalars", Decls: []ir.Decl{st, empty}}}}
}

func TestScalarPacketRoundTrip(t *testing.T) {
	generated := []string{generateOne(t, scalarsUnit())}
	driver := `
local v = { flag = true, a = 200, b = 50000, c = 4000000000, d = { lo = 3000000000, hi = 5 } }
local bytes, bits = Moo2.pack_Scalars(v)
local v2 = Moo2.unpack_Scalars(bytes, #bytes)
if not (v2.flag == true and v2.a == 200 and v2.b == 50000 and v2.c == 4000000000 and v2.d.lo == 3000000000 and v2.d.hi == 5) then
	error("scalar round-trip mismatch")
end
if bits ~= 121 then error("unexpected bit count " .. bits) end
local e = Moo2.pack_Heartbeat({})
if e ~= "" then error("empty type must pack to zero bytes") end
local e2 = Moo2.unpack_Heartbeat(e, 0)
print("PASS scalar-packet")`
	mustPass(t, generated, driver)
}

func tableUnit() *ir.Unit {
	st := &ir.Struct{
		Name:    "State",
		IsTable: true,
		Fields: []*ir.Field{
			{Name: "flag", Type: ir.FieldType{Kind: ir.TBool}},
			{Name: "a", Type: ir.FieldType{Kind: ir.TInt, Width: 8}},
			{Name: "c", Type: ir.FieldType{Kind: ir.TInt, Width: 32}},
			{Name: "d", Type: ir.FieldType{Kind: ir.TInt, Width: 64}},
		},
	}
	empty := &ir.Struct{Name: "Empty", IsTable: true, Fields: nil}
	return &ir.Unit{Files: []*ir.File{{Base: "State", Tables: []*ir.Struct{st, empty}}}}
}

func TestEmptyForm1Table(t *testing.T) {
	generated := []string{generateOne(t, tableUnit())}
	driver := `
local bytes = Moo2.save_Empty({})
if bytes ~= "\x01\x00\x00\x00\x00\x00\x00\x00\x00\x00" then
	error("empty table bytes mismatch: " .. string.format("%02x", string.byte(bytes, 1)))
end
local rep, v = Moo2.load_Empty(bytes)
if rep.verdict ~= "read" then error("empty table must read") end
if Moo2.save_Empty(v) ~= bytes then error("empty table round-trip mismatch") end
print("PASS empty-table")`
	mustPass(t, generated, driver)
}

func TestScalarForm1Table(t *testing.T) {
	generated := []string{generateOne(t, tableUnit())}
	driver := `
local v = { flag = true, a = 200, c = 4000000000, d = { lo = 3000000000, hi = 5 } }
local bytes = Moo2.save_State(v)
local rep, v2 = Moo2.load_State(bytes)
if rep.verdict ~= "read" then error("scalar table must read: " .. tostring(rep.refused)) end
if not (v2.flag == true and v2.a == 200 and v2.c == 4000000000 and v2.d.lo == 3000000000 and v2.d.hi == 5) then
	error("scalar table round-trip mismatch")
end
if Moo2.save_State(v2) ~= bytes then error("scalar table resave mismatch") end
local z = Moo2.save_State({ flag = false, a = 0, c = 0, d = { lo = 0, hi = 0 } })
if z ~= "\x01\x00\x00\x00\x00\x00\x00\x00\x00\x00" then error("all-default scalar table must be the empty table bytes") end
print("PASS scalar-table")`
	mustPass(t, generated, driver)
}

// TestNonzeroPaddingNegativeControl mutates exact.bin's unused final-byte bits
// to nonzero and requires the reader to flip from accepted to refused.
func TestNonzeroPaddingNegativeControl(t *testing.T) {
	exact := readFixture(t, filepath.Join("testdata", "wire", "packet-end", "exact.bin"))
	mutated := make([]byte, len(exact))
	copy(mutated, exact)
	mutated[0] |= 0xf8 // set the five unused bits of the final byte

	driver := fmt.Sprintf(`
local function verdict(data)
	local r = Moo2.reader_new(data, #data)
	Moo2.get_bits(r, 3)
	Moo2.end_read(r)
	return "accepted"
end
	local ok, err = pcall(verdict, %s)
if not ok then error("exact must be accepted") end
ok, err = pcall(verdict, %s)
if ok or err.reason ~= "padding" then error("mutated padding must refuse as padding") end
print("PASS negative-control")`, mooBytes(exact), mooBytes(mutated))

	mustPass(t, nil, driver)
}
