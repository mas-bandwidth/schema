//go:build schema_leg_lua2

// The lua2 foundation oracle suite: it generates the runtime and a minimal
// unit, then runs emitted Lua 5.4 under `lua` against the shared wire
// fixtures — probebits, the packet-end vectors, the canonical-LEB128
// refusals, the lone-surrogate UTF-8 refusal, the empty/scalar packet and
// empty/scalar table round-trips, the fixed-form round-trip, and a negative
// control that mutates nonzero padding into a refusal.
package lua2

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// lua2run executes driver.lua with `lua` (Lua 5.4.8) in dir with a 60-second
// timeout. It never skips: a missing interpreter or a failing driver is a
// test failure.
func lua2run(t *testing.T, dir string) {
	t.Helper()
	lua := "lua"
	if _, err := exec.LookPath(lua); err != nil {
		if _, err2 := exec.LookPath("lua5.4"); err2 == nil {
			lua = "lua5.4"
		} else {
			t.Fatalf("lua (5.4) is not on PATH — install Lua 5.4 to run the lua2 oracle")
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, lua, "driver.lua")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatalf("lua2run timed out after 60s")
	}
	if err != nil {
		t.Fatalf("lua2run failed: %v\n%s", err, out)
	}
}

// foundationUnit is the smallest unit that exercises this slot's whole
// surface: a scalar packet, an empty packet, a scalar variable table, an
// empty variable table, and a fixed table.
func foundationUnit() *ir.Unit {
	boolT := ir.FieldType{Kind: ir.TBool}
	u8 := ir.FieldType{Kind: ir.TInt, Width: 8}
	u16 := ir.FieldType{Kind: ir.TInt, Width: 16}
	u32 := ir.FieldType{Kind: ir.TInt, Width: 32}
	u64 := ir.FieldType{Kind: ir.TInt, Width: 64}

	scalar := &ir.Struct{Name: "Scalar", Fields: []*ir.Field{
		{Name: "flag", Type: boolT},
		{Name: "a", Type: u8},
		{Name: "b", Type: u16},
		{Name: "c", Type: u32},
		{Name: "d", Type: u64},
	}}
	empty := &ir.Struct{Name: "Empty"}

	rec := &ir.Struct{Name: "Rec", IsTable: true, Fields: []*ir.Field{
		{Name: "flag", Type: boolT},
		{Name: "a", Type: u8},
		{Name: "b", Type: u16},
		{Name: "c", Type: u32},
		{Name: "d", Type: u64},
	}}
	nothing := &ir.Struct{Name: "Nothing", IsTable: true}
	fixedRec := &ir.Struct{Name: "FixedRec", IsTable: true, FixedDeclared: true, Fields: []*ir.Field{
		{Name: "flag", Type: boolT},
		{Name: "a", Type: u8},
		{Name: "b", Type: u16},
	}}

	return &ir.Unit{
		Package:    "fnd",
		ProtocolId: 0x1122334455667788,
		Files: []*ir.File{{
			Base:   "Fnd",
			Path:   "Fnd.schema",
			Decls:  []ir.Decl{scalar, empty},
			Tables: []*ir.Struct{rec, nothing, fixedRec},
		}},
		DeclFile: map[string]string{"Scalar": "Fnd", "Empty": "Fnd"},
		Structs:  map[string]*ir.Struct{"Scalar": scalar, "Empty": empty},
		Tables:   map[string]*ir.Struct{"Rec": rec, "Nothing": nothing, "FixedRec": fixedRec},
	}
}

// repoPath resolves a path relative to the repository root, so the test works
// whatever directory go test is invoked from.
func repoPath(t *testing.T, rel string) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	dir := wd
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return filepath.Join(dir, rel)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("repository root not found from %s", wd)
		}
		dir = parent
	}
}

func readHexFile(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(repoPath(t, rel))
	if err != nil {
		t.Fatal(err)
	}
	var sb strings.Builder
	for _, c := range data {
		fmt.Fprintf(&sb, "%02x", c)
	}
	return sb.String()
}

func readBitsFile(t *testing.T, rel string) int {
	t.Helper()
	data, err := os.ReadFile(repoPath(t, rel))
	if err != nil {
		t.Fatal(err)
	}
	n, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatalf("parsing %s: %v", rel, err)
	}
	return n
}

func TestFoundationOracle(t *testing.T) {
	files, err := Generate(foundationUnit())
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}

	driver := driverLua(
		readHexFile(t, "testdata/wire/probebits.bin"),
		readBitsFile(t, "testdata/wire/probebits.bits"),
		readHexFile(t, "testdata/wire/packet-end/exact.bin"),
		readBitsFile(t, "testdata/wire/packet-end/exact.bits"),
		readHexFile(t, "testdata/wire/packet-end/padding.bin"),
		readHexFile(t, "testdata/wire/packet-end/trailing.bin"),
	)
	if err := os.WriteFile(filepath.Join(dir, "driver.lua"), []byte(driver), 0o644); err != nil {
		t.Fatal(err)
	}

	lua2run(t, dir)
}

func driverLua(probebitsHex string, probebitsBits int, exactHex string, exactBits int, paddingHex, trailingHex string) string {
	d := `package.path = "./?.lua;" .. package.path

local rt = require("schema_lua2_runtime")
local fnd = require("Fnd")

local function ok(cond, msg)
  if not cond then error("ASSERT FAILED: " .. msg, 2) end
end

local function refuses(fn, msg)
  local ran = pcall(fn)
  ok(not ran, msg)
end

-- 1. probebits: LSB-first bits, low-32-first groups above 32
do
  local data = rt.hex("@PROBEBITS_HEX@")
  local r = rt.BitReader.new(data, #data)
  local small = r:getValue(9)
  local boundary = r:getValue(33)
  local wide = r:getValue(64)
  local sensor = r:getValue(32)
  local nonce = r:getValue(64)
  ok(r.bits_read == @PROBEBITS_BITS@, "probebits bit count")
  r:finish()
  local w = rt.BitWriter.new()
  w:putValue(small, 9)
  w:putValue(boundary, 33)
  w:putValue(wide, 64)
  w:putValue(sensor, 32)
  w:putValue(nonce, 64)
  w:flush()
  ok(w.bits_written == @PROBEBITS_BITS@, "probebits written bit count")
  ok(rt.toHex(w:bytes()) == "@PROBEBITS_HEX@", "probebits byte identity")
end

-- 2. packet-end: exact accepted, padding and trailing refused
do
  local r = rt.BitReader.new(rt.hex("@EXACT_HEX@"), 1)
  ok(r:getValue(3) == 3, "exact value")
  local bits = r.bits_read
  r:finish()
  ok(bits == @EXACT_BITS@, "exact bit count")
end
refuses(function()
  local r = rt.BitReader.new(rt.hex("@PADDING_HEX@"), 1)
  r:getValue(3)
  r:finish()
end, "padding refused")
refuses(function()
  local r = rt.BitReader.new(rt.hex("@TRAILING_HEX@"), 2)
  r:getValue(3)
  r:finish()
end, "trailing refused")

-- 3. canonical unsigned LEB128: valid, non-minimal and overflow refusals
do
  local v, p = rt.leb128Read(rt.hex("00"), 1)
  ok(v == 0 and p == 2, "leb zero")
  v, p = rt.leb128Read(rt.hex("7f"), 1)
  ok(v == 127 and p == 2, "leb 127")
  v, p = rt.leb128Read(rt.hex("8001"), 1)
  ok(v == 128 and p == 3, "leb 128")
  v, p = rt.leb128Read(rt.hex("ffffffffffffffffff01"), 1)
  ok(p == 11, "leb 64-bit maximum accepted")
end
refuses(function() rt.leb128Read(rt.hex("8000"), 1) end, "non-minimal leb128 refused")
refuses(function() rt.leb128Read(rt.hex("8080808080808080808001"), 1) end, "11-byte leb128 overflow refused")
refuses(function() rt.leb128Read(rt.hex("ffffffffffffffffff02"), 1) end, "10th-byte overflow refused")

-- 4. strict UTF-8: a lone surrogate refuses
ok(rt.utf8Ok(rt.hex("41")), "ascii accepted")
ok(rt.utf8Ok(rt.hex("c3a9")), "two-byte accepted")
ok(not rt.utf8Ok(rt.hex("eda080")), "lone surrogate refused")
ok(not rt.utf8Ok(rt.hex("c080")), "overlong refused")
ok(not rt.utf8Ok(rt.hex("f4908080")), "above U+10FFFF refused")

-- 5. empty and scalar packet round-trips through the emitted module
do
  local bytes = fnd.Empty.Write({})
  ok(#bytes == 0, "empty packet is zero bytes")
  ok(type(fnd.Empty.Read(bytes)) == "table", "empty packet round-trip")
end
do
  local input = { flag = true, a = 0xAB, b = 0xCDEF, c = 0xDEADBEEF, d = 0x1122334455667788 }
  local out = fnd.Scalar.Read(fnd.Scalar.Write(input))
  ok(out.flag == true, "scalar flag")
  ok(out.a == 0xAB, "scalar a")
  ok(out.b == 0xCDEF, "scalar b")
  ok(out.c == 0xDEADBEEF, "scalar c")
  ok(out.d == 0x1122334455667788, "scalar d")
  local out0 = fnd.Scalar.Read(fnd.Scalar.Write({ flag = false, a = 0, b = 0, c = 0, d = 0 }))
  ok(out0.flag == false and out0.a == 0 and out0.b == 0 and out0.c == 0 and out0.d == 0, "scalar defaults")
end

-- 6. empty Form-1 table round-trip
do
  local bytes = fnd.Nothing.Save({})
  ok(rt.toHex(bytes) == "01000000000000000000", "empty table bytes")
  local rpt = rt.newReport()
  local v = fnd.Nothing.Load(bytes, rpt)
  ok(v ~= nil and rpt.refused == false, "empty table round-trip")
end

-- 7. scalar Form-1 table round-trip (elision + byte identity)
do
  local input = { flag = true, a = 7, b = 0x1234, c = 0, d = 0x0102030405060708 }
  local bytes = fnd.Rec.Save(input)
  local rpt = rt.newReport()
  local out = fnd.Rec.Load(bytes, rpt)
  ok(rpt.refused == false, "rec load no refusal")
  ok(out.flag == true, "rec flag")
  ok(out.a == 7, "rec a")
  ok(out.b == 0x1234, "rec b")
  ok(out.c == 0, "rec c elided")
  ok(out.d == 0x0102030405060708, "rec d")
  ok(rt.toHex(fnd.Rec.Save(out)) == rt.toHex(bytes), "rec byte identity")
end

-- 8. fixed-form (Form-3) round-trip
do
  local input = { flag = true, a = 42, b = 0xBEEF }
  local bytes = fnd.FixedRec.FixedSave(input)
  local rpt = rt.newReport()
  local out = fnd.FixedRec.FixedLoad(bytes, rpt)
  ok(rpt.refused == false, "fixed load no refusal")
  ok(out.flag == true and out.a == 42 and out.b == 0xBEEF, "fixed values")
  ok(rt.toHex(fnd.FixedRec.FixedSave(out)) == rt.toHex(bytes), "fixed byte identity")
end

-- 9. NegativeControl: mutate the exact packet's final byte to set its unused
--    padding bits; the reader must refuse (the packet-end padding vector,
--    written as a mutation so the refusal is seen to fire on a changed byte).
do
  local data = rt.hex("@EXACT_HEX@")
  local mutated = string.char(string.byte(data, 1) | 0xF8)
  ok(rt.toHex(mutated) == "@PADDING_HEX@", "mutation equals the padding vector")
  refuses(function()
    local r = rt.BitReader.new(mutated, 1)
    r:getValue(3)
    r:finish()
  end, "nonzero-padding mutation refused")
end

print("lua2 foundation OK")
`
	d = strings.ReplaceAll(d, "@PROBEBITS_HEX@", probebitsHex)
	d = strings.ReplaceAll(d, "@PROBEBITS_BITS@", strconv.Itoa(probebitsBits))
	d = strings.ReplaceAll(d, "@EXACT_HEX@", exactHex)
	d = strings.ReplaceAll(d, "@EXACT_BITS@", strconv.Itoa(exactBits))
	d = strings.ReplaceAll(d, "@PADDING_HEX@", paddingHex)
	d = strings.ReplaceAll(d, "@TRAILING_HEX@", trailingHex)
	return d
}
