//go:build schema_leg_cpp2

package cpp2

import (
	"context"
	"embed"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/mas-bandwidth/schema/v3/internal/check"
	"github.com/mas-bandwidth/schema/v3/internal/parser"
	"github.com/mas-bandwidth/schema/v3/ir"
)

//go:embed cpp2_runtime.hpp
var runtimeHeader string

//go:embed runtime/*.hpp
var runtimeSlotHeaders embed.FS

// foundationSchema is the one unit the foundation oracle drives: the packet
// scalars (bool, bare uint8..uint64, bits(N), a ranged uint8) and the two
// Form-1 tables (an empty table and a bool+uint8..uint64 scalar table).
const foundationSchema = `package wiretest

type ProbeBits
{
    small    bits(9)
    boundary bits(33)
    wide     bits(64)
    sensor   uint32 | min = 0, max = 4294967295
    nonce    uint64 | min = 0, max = 18446744073709551615
}

type End
{
    value uint8 | max = 5
}

type ScalarPacket
{
    flag bool
    a uint8
    b uint16
    c uint32
    d uint64
}

table EmptyTable
{
}

table ScalarTable
{
    flag bool
    a uint8
    b uint16
    c uint32
    d uint64
}
`

// buildFoundationUnit parses and checks the foundation schema into an ir.Unit.
func buildFoundationUnit(t *testing.T) *ir.Unit {
	t.Helper()
	f, perrs := parser.Parse("Wire.schema", []byte(foundationSchema))
	if len(perrs) > 0 {
		t.Fatalf("parse: %v", perrs)
	}
	u, cerrs := check.Unit([]check.SourceFile{{
		Path:  "Wire.schema",
		Name:  "Wire.schema",
		Base:  "Wire",
		Bytes: []byte(foundationSchema),
		AST:   f,
	}})
	if len(cerrs) > 0 {
		t.Fatalf("check: %v", cerrs)
	}
	return u
}

// TestFoundationOracle emits the foundation unit, compiles it with the runtime
// under c++ -std=c++20 -O1 -Wall -Werror, and runs the oracle binary against the
// packet and table fixtures in testdata/wire.
func TestFoundationOracle(t *testing.T) {
	u := buildFoundationUnit(t)
	files, err := Generate(u)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}

	dir := t.TempDir()
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "cpp2_runtime.hpp"), []byte(runtimeHeader), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := stageRuntimeSlots(t, dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.cpp"), []byte(oracleMain), 0o644); err != nil {
		t.Fatal(err)
	}

	wireDir := filepath.Join("..", "..", "..", "testdata", "wire")
	packetEndDir := filepath.Join(wireDir, "packet-end")

	// The NegativeControl: the valid packet-end byte 0x03 mutated so its unused
	// padding bits are nonzero, written into this test's own temp dir.
	negative := t.TempDir()
	negPath := filepath.Join(negative, "negative.bin")
	if err := os.WriteFile(negPath, []byte{0xfb}, 0o644); err != nil {
		t.Fatal(err)
	}

	cpp2run(t, dir,
		filepath.Join(wireDir, "probebits.bin"),
		filepath.Join(wireDir, "probebits.bits"),
		packetEndDir,
		negPath,
	)
}

// stageRuntimeSlots writes every per-slot runtime header into dir, flat beside
// cpp2_runtime.hpp, so cpp2run compiles all 36 pre-wired runtime stubs.
func stageRuntimeSlots(t *testing.T, dir string) error {
	t.Helper()
	entries, err := runtimeSlotHeaders.ReadDir("runtime")
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := runtimeSlotHeaders.ReadFile("runtime/" + e.Name())
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, e.Name()), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// cpp2run compiles the emitted headers/sources plus the runtime with c++ and
// runs the resulting test binary. It never skips when a C++ compiler is
// installed.
func cpp2run(t *testing.T, dir string, binArgs ...string) {
	t.Helper()
	if _, err := exec.LookPath("c++"); err != nil {
		t.Skipf("c++ not installed: %v", err)
	}
	args := []string{"-std=c++20", "-O1", "-Wall", "-Werror", "-I", dir,
		filepath.Join(dir, "main.cpp"), "-o", filepath.Join(dir, "testbin")}
	if out, err := exec.Command("c++", args...).CombinedOutput(); err != nil {
		t.Fatalf("c++ failed: %v\n%s", err, out)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(dir, "testbin"), binArgs...)
	out, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatalf("test binary timed out after 60s")
	}
	if err != nil {
		t.Fatalf("test binary failed: %v\n%s", err, out)
	}
}

// oracleMain is the C++ oracle driver the foundation test compiles and runs.
const oracleMain = `#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <cstdint>
#include <fstream>
#include <string>
#include <vector>
#include <iterator>
#include "Wire.hpp"

static int failures = 0;
#define CHECK(cond) do { if (!(cond)) { std::fprintf(stderr, "FAIL: %s:%d: %s\n", __FILE__, __LINE__, #cond); failures++; } } while (0)

static std::vector<uint8_t> readFile(const std::string& path) {
    std::ifstream f(path, std::ios::binary);
    if (!f) { std::fprintf(stderr, "cannot open %s\n", path.c_str()); std::exit(2); }
    return std::vector<uint8_t>((std::istreambuf_iterator<char>(f)), std::istreambuf_iterator<char>());
}

static std::string readText(const std::string& path) {
    std::ifstream f(path, std::ios::binary);
    return std::string((std::istreambuf_iterator<char>(f)), std::istreambuf_iterator<char>());
}

// readPacket copies n bytes into an allocation that extends 8 bytes past the
// data, the packet reader's slack requirement (PACKET-WIRE-ALGORITHM.md §1).
static std::vector<uint8_t> readPacket(const std::string& path, int64_t* n) {
    std::vector<uint8_t> data = readFile(path);
    *n = (int64_t)data.size();
    data.resize((size_t)(*n + 8));
    return data;
}

int main(int argc, char** argv) {
    if (argc != 5) { std::fprintf(stderr, "usage: testbin probebits.bin probebits.bits packet-end-dir negative.bin\n"); return 2; }

    // ---- the probebits golden: LSB-first bits, low-32-first >32 ----
    {
        int64_t n = 0;
        std::vector<uint8_t> buf = readPacket(argv[1], &n);
        long expectedBits = std::atol(readText(argv[2]).c_str());
        CHECK(expectedBits == 202);
        wiretest::ProbeBits v;
        int64_t bits = 0;
        CHECK(wiretest::ProbeBits::Read(buf.data(), n, v, &bits));
        CHECK(bits == expectedBits);
        std::vector<uint8_t> out((size_t)wiretest::ProbeBits::MaxBytes);
        int64_t written = wiretest::ProbeBits::Write(v, out.data(), (int64_t)out.size());
        CHECK(written == n);
        CHECK(std::memcmp(out.data(), buf.data(), (size_t)written) == 0);
    }

    // ---- the packet-end corpus: exact accepted, padding and trailing refused ----
    {
        int64_t n = 0;
        std::vector<uint8_t> buf = readPacket(std::string(argv[3]) + "/exact.bin", &n);
        wiretest::End v;
        int64_t bits = 0;
        CHECK(wiretest::End::Read(buf.data(), n, v, &bits));
        CHECK(v.value == 3);
        CHECK(bits == 3);
    }
    {
        int64_t n = 0;
        std::vector<uint8_t> buf = readPacket(std::string(argv[3]) + "/padding.bin", &n);
        wiretest::End v;
        CHECK(!wiretest::End::Read(buf.data(), n, v, nullptr));
    }
    {
        int64_t n = 0;
        std::vector<uint8_t> buf = readPacket(std::string(argv[3]) + "/trailing.bin", &n);
        wiretest::End v;
        CHECK(!wiretest::End::Read(buf.data(), n, v, nullptr));
    }
    {
        // the NegativeControl: exact.bin mutated so its unused padding bits are set
        int64_t n = 0;
        std::vector<uint8_t> buf = readPacket(argv[4], &n);
        wiretest::End v;
        CHECK(!wiretest::End::Read(buf.data(), n, v, nullptr));
    }

    // ---- canonical unsigned LEB128 refusals (docs/SPEC-TABLES.md §3) ----
    {
        uint64_t out = 0;
        int64_t pos = 0;
        const uint8_t zero[] = {0x00};
        CHECK(cpp2rt::decodeUleb(zero, 1, pos, out) && out == 0 && pos == 1);
    }
    {
        uint64_t out = 0; int64_t pos = 0;
        const uint8_t nonmin[] = {0x80, 0x00};
        CHECK(!cpp2rt::decodeUleb(nonmin, 2, pos, out));
    }
    {
        uint64_t out = 0; int64_t pos = 0;
        const uint8_t nonmin[] = {0x81, 0x00};
        CHECK(!cpp2rt::decodeUleb(nonmin, 2, pos, out));
    }
    {
        uint64_t out = 0; int64_t pos = 0;
        uint8_t over[10];
        for (int i = 0; i < 10; i++) over[i] = 0xFF;
        CHECK(!cpp2rt::decodeUleb(over, 10, pos, out));
    }
    {
        uint64_t out = 0; int64_t pos = 0;
        uint8_t over[10];
        for (int i = 0; i < 10; i++) over[i] = 0x80;
        over[9] = 0x02;  // a value bit above the 64th
        CHECK(!cpp2rt::decodeUleb(over, 10, pos, out));
    }

    // ---- strict UTF-8 refusing a lone surrogate (SPEC §4.7) ----
    {
        const uint8_t surrogate[] = {0xED, 0xA0, 0x80};  // U+D800
        CHECK(!cpp2rt::utf8Valid(surrogate, 3));
        const uint8_t ascii[] = {'h', 'i'};
        CHECK(cpp2rt::utf8Valid(ascii, 2));
        const uint8_t two[] = {0xC2, 0xA2};  // U+00A2
        CHECK(cpp2rt::utf8Valid(two, 2));
    }

    // ---- an empty/scalar packet round-trip ----
    {
        wiretest::ScalarPacket v;
        v.flag = true; v.a = 7; v.b = 0x1234; v.c = 0xDEADBEEFu; v.d = 0x0123456789ABCDEFull;
        std::vector<uint8_t> out((size_t)wiretest::ScalarPacket::MaxBytes);
        int64_t written = wiretest::ScalarPacket::Write(v, out.data(), (int64_t)out.size());
        int64_t bits = 0;
        wiretest::ScalarPacket back;
        std::vector<uint8_t> slack((size_t)written + 8);
        std::memcpy(slack.data(), out.data(), (size_t)written);
        CHECK(wiretest::ScalarPacket::Read(slack.data(), written, back, &bits));
        CHECK(bits == 121);
        CHECK(back.flag == v.flag && back.a == v.a && back.b == v.b && back.c == v.c && back.d == v.d);
    }

    // ---- an empty Form-1 table round-trip ----
    {
        wiretest::EmptyTable v;
        std::vector<uint8_t> out;
        int64_t written = wiretest::EmptyTable::Save(v, out);
        CHECK(written == 10);
        CHECK(out.size() == 10 && out[0] == 1 && out[1] == 0);
        wiretest::EmptyTable back;
        cpp2rt::LoadReport report;
        CHECK(wiretest::EmptyTable::Load(out.data(), (int64_t)out.size(), back, &report));
        CHECK(!report.refused);
    }

    // ---- a scalar Form-1 table round-trip ----
    {
        wiretest::ScalarTable v;
        v.flag = true; v.a = 9; v.b = 1000; v.c = 100000; v.d = 1000000000000ull;
        std::vector<uint8_t> out;
        wiretest::ScalarTable::Save(v, out);
        wiretest::ScalarTable back;
        cpp2rt::LoadReport report;
        CHECK(wiretest::ScalarTable::Load(out.data(), (int64_t)out.size(), back, &report));
        CHECK(!report.refused);
        CHECK(back.flag == v.flag && back.a == v.a && back.b == v.b && back.c == v.c && back.d == v.d);
    }

    if (failures != 0) { std::fprintf(stderr, "%d failure(s)\n", failures); return 1; }
    return 0;
}
`
