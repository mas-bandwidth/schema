//go:build schema_leg_csharp2

package csharp2

import (
	"bytes"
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

// csharp2run compiles and runs emitted C# (.NET 10) in a scratch directory.
// It returns the combined stdout+stderr of the run for the test to log. It
// never skips: a missing toolchain or a build/run failure fails the test.
func csharp2run(t *testing.T, files map[string][]byte) string {
	t.Helper()
	dir := t.TempDir()
	csproj := `<Project Sdk="Microsoft.NET.Sdk">
  <PropertyGroup>
    <OutputType>Exe</OutputType>
    <TargetFramework>net10.0</TargetFramework>
    <AssemblyName>app</AssemblyName>
    <Nullable>disable</Nullable>
    <ImplicitUsings>disable</ImplicitUsings>
  </PropertyGroup>
</Project>
`
	if err := os.WriteFile(filepath.Join(dir, "Prog.csproj"), []byte(csproj), 0o644); err != nil {
		t.Fatalf("writing Prog.csproj: %v", err)
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), content, 0o644); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
	}
	env := append(os.Environ(),
		"DOTNET_CLI_HOME="+filepath.Join(dir, ".dotnet"),
		"DOTNET_CLI_TELEMETRY_OPTOUT=1",
		"DOTNET_NOLOGO=1",
	)
	runCmd(t, dir, env, 60*time.Second, "dotnet", "build", "Prog.csproj", "-v", "q")
	output := runCmd(t, dir, env, 60*time.Second, filepath.Join(dir, "bin", "Debug", "net10.0", "app"))
	return output
}

func runCmd(t *testing.T, dir string, env []string, timeout time.Duration, name string, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	cmd.Env = env
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		t.Fatalf("%s %v failed: %v\noutput:\n%s", name, args, err, out.String())
	}
	return out.String()
}

// foundationUnit is a hand-built checked unit exercising the foundation:
// an empty packet, a scalar packet, an empty table and a scalar table.
func foundationUnit() *ir.Unit {
	intField := func(name string, signed bool, width int) *ir.Field {
		return &ir.Field{Name: name, Type: ir.FieldType{Kind: ir.TInt, Signed: signed, Width: width}}
	}
	packetFields := []*ir.Field{
		{Name: "active", Type: ir.FieldType{Kind: ir.TBool}},
		intField("u8", false, 8),
		intField("u16", false, 16),
		intField("u32", false, 32),
		intField("u64", false, 64),
	}
	packetItems := make([]ir.Item, len(packetFields))
	for i, f := range packetFields {
		packetItems[i] = &ir.FieldItem{F: f}
	}
	empty := &ir.Struct{Name: "Empty"}
	scalarPacket := &ir.Struct{Name: "ScalarPacket", Items: packetItems, Fields: packetFields}
	emptyTable := &ir.Struct{Name: "EmptyTable", IsTable: true}
	tableFields := []*ir.Field{
		{Name: "active", Type: ir.FieldType{Kind: ir.TBool}},
		intField("u8", false, 8),
		intField("u16", false, 16),
		intField("u32", false, 32),
		intField("u64", false, 64),
	}
	tableItems := make([]ir.Item, len(tableFields))
	for i, f := range tableFields {
		tableItems[i] = &ir.FieldItem{F: f}
	}
	scalarTable := &ir.Struct{Name: "ScalarTable", IsTable: true, Items: tableItems, Fields: tableFields}
	file := &ir.File{
		Base:   "Foundation",
		Decls:  []ir.Decl{empty, scalarPacket},
		Tables: []*ir.Struct{emptyTable, scalarTable},
	}
	return &ir.Unit{
		Package:    "foundation",
		ProtocolId: 0x1,
		Files:      []*ir.File{file},
		DeclFile:   map[string]string{},
		Consts:     map[string]*ir.Const{},
		Enums:      map[string]*ir.Enum{},
		Flags:      map[string]*ir.Flags{},
		Structs:    map[string]*ir.Struct{"Empty": empty, "ScalarPacket": scalarPacket},
		Unions:     map[string]*ir.Union{},
		Tables:     map[string]*ir.Struct{"EmptyTable": emptyTable, "ScalarTable": scalarTable},
	}
}

func hexBytes(b []byte) string {
	var sb strings.Builder
	for i, c := range b {
		if i > 0 {
			sb.WriteByte(',')
		}
		fmt.Fprintf(&sb, "0x%02x", c)
	}
	return sb.String()
}

// TestFoundationOracle proves the foundation runtime and emitted codecs
// against the shared fixtures: the packet bit stream, the packet end verdicts,
// canonical LEB128, strict UTF-8, packet and Form-1 table round trips, and a
// negative control that mutates nonzero padding into a refusal.
func TestFoundationOracle(t *testing.T) {
	probebits := readFixture(t, "../../../testdata/wire/probebits.bin")
	probebitsBits := readFixture(t, "../../../testdata/wire/probebits.bits")
	exact := readFixture(t, "../../../testdata/wire/packet-end/exact.bin")
	exactBits := readFixture(t, "../../../testdata/wire/packet-end/exact.bits")
	padding := readFixture(t, "../../../testdata/wire/packet-end/padding.bin")
	trailing := readFixture(t, "../../../testdata/wire/packet-end/trailing.bin")

	probebitsBitCount, err := strconv.Atoi(strings.TrimSpace(string(probebitsBits)))
	if err != nil {
		t.Fatalf("probebits.bits is not an integer: %v", err)
	}
	exactBitCount, err := strconv.Atoi(strings.TrimSpace(string(exactBits)))
	if err != nil {
		t.Fatalf("exact.bits is not an integer: %v", err)
	}

	files, err := Generate(foundationUnit())
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if _, ok := files[runtimeFile]; !ok {
		t.Fatalf("Generate omitted the runtime file %s; emitted %v", runtimeFile, keys(files))
	}
	if _, ok := files["Foundation.cs"]; !ok {
		t.Fatalf("Generate omitted Foundation.cs; emitted %v", keys(files))
	}

	harness := fmt.Sprintf(harnessSrc, hexBytes(probebits), probebitsBitCount,
		hexBytes(exact), exactBitCount, hexBytes(padding), hexBytes(trailing))
	files["Program.cs"] = []byte(harness)

	output := csharp2run(t, files)
	t.Logf("csharp2run output:\n%s", output)
}

func readFixture(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading fixture %s: %v", path, err)
	}
	return b
}

func keys(files map[string][]byte) []string {
	var out []string
	for k := range files {
		out = append(out, k)
	}
	return out
}

const harnessSrc = `using System;
using System.IO;
using System.Text;
using Schema;

class Program
{
    static int failures = 0;

    static readonly byte[] Probebits = { %[1]s };
    static readonly int ProbebitsBits = %[2]d;
    static readonly byte[] Exact = { %[3]s };
    static readonly int ExactBits = %[4]d;
    static readonly byte[] Padding = { %[5]s };
    static readonly byte[] Trailing = { %[6]s };

    static void Check(string name, Action fn)
    {
        try { fn(); Console.WriteLine("PASS " + name); }
        catch (Exception e) { failures++; Console.WriteLine("FAIL " + name + ": " + e.GetType().Name + ": " + e.Message); }
    }

    static void Assert(bool cond, string msg) { if (!cond) throw new Exception(msg); }

    static void AssertRefused(Action fn, string msg)
    {
        try { fn(); }
        catch (Refused) { return; }
        catch (Exception e) { throw new Exception(msg + " (threw " + e.GetType().Name + ": " + e.Message + ")"); }
        throw new Exception(msg + " (no refusal)");
    }

    static int Main()
    {
        Check("probebits-roundtrip", ProbebitsRoundtrip);
        Check("packet-end-exact", PacketEndExact);
        Check("packet-end-padding-refused", PacketEndPadding);
        Check("packet-end-trailing-refused", PacketEndTrailing);
        Check("leb128-non-minimal-refused", LebNonMinimal);
        Check("leb128-overflow-refused", LebOverflow);
        Check("utf8-lone-surrogate-refused", Utf8Surrogate);
        Check("empty-packet-roundtrip", EmptyPacket);
        Check("scalar-packet-roundtrip", ScalarPacketRoundtrip);
        Check("empty-table-roundtrip", EmptyTableRoundtrip);
        Check("scalar-table-roundtrip", ScalarTableRoundtrip);
        Check("negative-control-padding", NegativeControl);
        if (failures != 0)
        {
            Console.WriteLine(failures + " check(s) failed");
            return 1;
        }
        Console.WriteLine("all checks passed");
        return 0;
    }

    static void ProbebitsRoundtrip()
    {
        var r = new BitReader(Probebits, Probebits.Length);
        ulong small = r.GetValue(9);
        ulong boundary = r.GetValue(33);
        ulong wide = r.GetValue(64);
        uint sensor = (uint)r.GetValue(32);
        ulong nonce = r.GetValue(64);
        Assert(r.BitsRead == ProbebitsBits, "probebits bit count is " + r.BitsRead + ", want " + ProbebitsBits);
        r.Finish();

        var buf = new byte[Probebits.Length + 8];
        var w = new BitWriter(buf);
        w.PutValue(small, 9);
        w.PutValue(boundary, 33);
        w.PutValue(wide, 64);
        w.PutValue(sensor, 32);
        w.PutValue(nonce, 64);
        w.Flush();
        Assert(w.BytesWritten() == Probebits.Length, "round-trip byte count is " + w.BytesWritten() + ", want " + Probebits.Length);
        for (int i = 0; i < Probebits.Length; i++) Assert(buf[i] == Probebits[i], "byte " + i + " differs");
    }

    static void PacketEndExact()
    {
        var r = new BitReader(Exact, Exact.Length);
        uint v = r.GetBits(3);
        Assert(v == 3, "exact value is " + v);
        Assert(r.BitsRead == ExactBits, "exact bit count is " + r.BitsRead + ", want " + ExactBits);
        r.Finish();
    }

    static void PacketEndPadding()
    {
        var r = new BitReader(Padding, Padding.Length);
        uint v = r.GetBits(3);
        Assert(v == 3, "padding value is " + v);
        AssertRefused(() => r.Finish(), "padding must refuse");
    }

    static void PacketEndTrailing()
    {
        var r = new BitReader(Trailing, Trailing.Length);
        uint v = r.GetBits(3);
        Assert(v == 3, "trailing value is " + v);
        AssertRefused(() => r.Finish(), "trailing must refuse");
    }

    static void LebNonMinimal()
    {
        int p = 0;
        AssertRefused(() => Leb.Read(new byte[] { 0x80, 0x00 }, ref p, 2), "0x80 0x00 non-minimal");
        p = 0;
        AssertRefused(() => Leb.Read(new byte[] { 0x81, 0x00 }, ref p, 2), "0x81 0x00 non-minimal");
        p = 0;
        ulong z = Leb.Read(new byte[] { 0x00 }, ref p, 1);
        Assert(z == 0, "0x00 must read as zero");
    }

    static void LebOverflow()
    {
        int p = 0;
        byte[] ten = new byte[] { 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x02 };
        AssertRefused(() => Leb.Read(ten, ref p, 10), "tenth byte with a bit above the 64th must refuse");
        p = 0;
        byte[] eleven = new byte[] { 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x00 };
        AssertRefused(() => Leb.Read(eleven, ref p, 11), "eleven bytes must refuse");
    }

    static void Utf8Surrogate()
    {
        Assert(!Utf8.Valid(new byte[] { 0xED, 0xA0, 0x80 }, 3), "lone surrogate must refuse");
        Assert(!Utf8.Valid(new byte[] { 0xC0, 0x80 }, 2), "overlong form must refuse");
        byte[] hello = Encoding.UTF8.GetBytes("hello");
        Assert(Utf8.Valid(hello, hello.Length), "valid text must be accepted");
    }

    static void EmptyPacket()
    {
        var e = new Empty();
        var buf = new byte[8];
        var w = new BitWriter(buf);
        e.Write(w);
        w.Flush();
        Assert(w.BytesWritten() == 0, "empty packet writes zero bytes");
        var r = new BitReader(buf, 0);
        var e2 = Empty.Read(r);
        r.Finish();
        Assert(e2 != null, "empty packet reads back");
    }

    static void ScalarPacketRoundtrip()
    {
        var p = new ScalarPacket();
        p.Active = true;
        p.U8 = 0xAB;
        p.U16 = 0x1234;
        p.U32 = 0xDEADBEEFu;
        p.U64 = 0x0123456789ABCDEFUL;
        var buf = new byte[64];
        var w = new BitWriter(buf);
        p.Write(w);
        w.Flush();
        long n = w.BytesWritten();
        Assert(n == 16, "scalar packet is 16 bytes, got " + n);
        var r = new BitReader(buf, n);
        var q = ScalarPacket.Read(r);
        r.Finish();
        Assert(q.Active == p.Active && q.U8 == p.U8 && q.U16 == p.U16 && q.U32 == p.U32 && q.U64 == p.U64, "scalar round-trip values");
    }

    static void EmptyTableRoundtrip()
    {
        var t = new EmptyTable();
        byte[] data = t.Save();
        Assert(data.Length == 10, "empty table is 10 bytes, got " + data.Length);
        Assert(data[0] == 1, "form byte is 1");
        var report = new LoadReport();
        var t2 = EmptyTable.Load(data, report);
        Assert(t2 != null, "empty table loads");
    }

    static void ScalarTableRoundtrip()
    {
        var t = new ScalarTable();
        t.Active = true;
        t.U8 = 1;
        t.U16 = 2;
        t.U32 = 3;
        t.U64 = 4;
        byte[] d1 = t.Save();
        var report = new LoadReport();
        var t2 = ScalarTable.Load(d1, report);
        byte[] d2 = t2.Save();
        Assert(d1.Length == d2.Length, "re-save length differs");
        for (int i = 0; i < d1.Length; i++) Assert(d1[i] == d2[i], "re-save byte " + i + " differs");
        Assert(t2.Active && t2.U8 == 1 && t2.U16 == 2 && t2.U32 == 3 && t2.U64 == 4, "table values");
    }

    static void NegativeControl()
    {
        var p = new ScalarPacket();
        p.Active = true;
        p.U8 = 0x01;
        p.U16 = 0;
        p.U32 = 0;
        p.U64 = 0;
        var buf = new byte[64];
        var w = new BitWriter(buf);
        p.Write(w);
        w.Flush();
        long n = w.BytesWritten();
        Assert(n == 16, "negative control packet is 16 bytes, got " + n);
        buf[n - 1] |= 0xFE;
        var slice = new byte[n];
        Array.Copy(buf, slice, n);
        string path = Path.Combine(Directory.GetCurrentDirectory(), "negative-control.bin");
        File.WriteAllBytes(path, slice);
        var readback = File.ReadAllBytes(path);
        Assert(readback.Length == n, "negative control file length is " + readback.Length + ", want " + n);
        var r = new BitReader(readback, readback.Length);
        AssertRefused(() => { ScalarPacket.Read(r); r.Finish(); }, "nonzero padding must refuse");
    }
}
`
