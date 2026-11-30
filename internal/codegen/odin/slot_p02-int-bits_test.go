package odin

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mas-bandwidth/schema/v3/internal/check"
	"github.com/mas-bandwidth/schema/v3/internal/parser"
	"github.com/mas-bandwidth/schema/v3/internal/slowtest"
	"github.com/mas-bandwidth/schema/v3/ir"
)

// TestSlot_Odin_P02IntBits holds the p02-int-bits card gate. The emitter half
// runs always and pins the generated Odin surface of the int-bits constructs
// (bits(N) at 9/33/64, full-range bare intN/uintN, and bool) to its exact
// wire calls and write-side refusals. The wire half shells out to the Odin
// test runner, so it is gated behind the slow half and the toolchain.
func TestSlot_Odin_P02IntBits(t *testing.T) {
	t.Parallel()
	t.Run("emitter", func(t *testing.T) {
		t.Parallel()
		root := repoRoot(t)
		u := loadOdinUnit(t, filepath.Join(root, "examples"))
		if err := emitIntBits(u); err != nil {
			t.Fatal(err)
		}
		wire := string(intBitsFiles["Wire.odin"])
		mustContain(t, wire,
			"ProbeBits :: struct {",
			"small : u32,",
			"boundary : u64,",
			"wide : u64,",
			"sensor : u32,",
			"nonce : u64,",
			// bits(9): the write refuses a value above 2^9-1 before it rides.
			"if value.small > 511 {",
			"schema_runtime.put_value(stream, u64(value.small), 9)",
			// bits(33): the low-32-first split is the runtime put_value's own.
			"if value.boundary > 8589934591 {",
			"schema_runtime.put_value(stream, value.boundary, 33)",
			// bits(64): exactly 64 bits, no width guard (the storage is 64).
			"schema_runtime.put_value(stream, value.wide, 64)",
			// full-range uint32/uint64 ride as raw bits of their storage width.
			"schema_runtime.put_value(stream, u64(value.sensor), 32)",
			"schema_runtime.put_value(stream, value.nonce, 64)",
			// the read side routes every field through the checked get_value.
			"schema_runtime.get_value(stream, 9)",
			"schema_runtime.get_value(stream, 33)",
			"schema_runtime.get_value(stream, 64)",
			"schema_runtime.get_value(stream, 32)",
			"value.small = u32(v0)",
			"value.boundary = v1",
		)
		// the generated reader never indexes the buffer itself: a truncated
		// stream must reach the runtime's exhaustion check, not raw memory.
		mustNotContain(t, wire, "stream.data[")

		bench := loadOdinUnit(t, filepath.Join(root, "bench", "corpus", "Bench.schema"))
		if err := emitIntBits(bench); err != nil {
			t.Fatal(err)
		}
		bsrc := string(intBitsFiles["Bench.odin"])
		mustContain(t, bsrc,
			"BenchBits :: struct {",
			"b7 : u32,",
			"b13 : u32,",
			"b23 : u32,",
			"b3 : u32,",
			"b32 : u32,",
			"b11 : u32,",
			"b19 : u32,",
			"b48 : u64,",
			"if value.b7 > 127 {",
			"if value.b13 > 8191 {",
			"if value.b23 > 8388607 {",
			"if value.b3 > 7 {",
			"if value.b11 > 2047 {",
			"if value.b19 > 524287 {",
			"if value.b48 > 281474976710655 {",
			"schema_runtime.put_value(stream, u64(value.b7), 7)",
			"schema_runtime.put_value(stream, value.b48, 48)",
			"value.b48 = v7",
		)
		// bits(32) is exactly its storage width: no width guard.
		mustNotContain(t, bsrc, "value.b32 >")

		// a synthetic unit pins the signed and bool constructs the corpus
		// never puts in a pure int-bits struct.
		signed := loadOdinUnit(t, writeSynthetic(t, syntheticSignedBits))
		if err := emitIntBits(signed); err != nil {
			t.Fatal(err)
		}
		ssrc := string(intBitsFiles["Signed.odin"])
		mustContain(t, ssrc,
			"s8 : i8,",
			"s16 : i16,",
			"s32 : i32,",
			"s64 : i64,",
			"u8v : u8,",
			"u64v : u64,",
			"flag : bool,",
			// a signed bare integer casts through its same-width unsigned
			// first, so the sign extension cannot corrupt the neighboring bits.
			"schema_runtime.put_value(stream, u64(u8(value.s8)), 8)",
			"schema_runtime.put_value(stream, u64(u16(value.s16)), 16)",
			"schema_runtime.put_value(stream, u64(u32(value.s32)), 32)",
			"schema_runtime.put_value(stream, u64(value.s64), 64)",
			"schema_runtime.put_value(stream, u64(value.u8v), 8)",
			"schema_runtime.put_value(stream, value.u64v, 64)",
			"schema_runtime.put_value(stream, u64(u8(value.flag)), 1)",
			"value.s8 = i8(v0)",
			"value.s64 = i64(v3)",
			"value.flag = v6 != 0",
		)
	})

	t.Run("wire", func(t *testing.T) {
		t.Parallel()
		slowtest.Gate(t, "the Odin toolchain (odin test)")
		odinBinary(t)
		runIntBitsWire(t)
	})
}

// TestSlot_Odin_P02IntBitsNegativeControl truncates the probebits golden by
// one byte in a t.TempDir() copy and requires the read to refuse: the last
// 64-bit value straddles the final byte, so a byte short must exhaust.
func TestSlot_Odin_P02IntBitsNegativeControl(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	u := loadOdinUnit(t, filepath.Join(root, "examples"))
	if err := emitIntBits(u); err != nil {
		t.Fatal(err)
	}
	// pure-Go: the read half is what makes the truncated read refuse — it
	// routes every field through the checked get_value, so a byte short of
	// the wide `nonce` field exhausts instead of reading unowned memory.
	wire := string(intBitsFiles["Wire.odin"])
	mustContain(t, wire, "schema_runtime.get_value(stream, 64)")
	mustNotContain(t, wire, "stream.data[")

	t.Run("truncate", func(t *testing.T) {
		t.Parallel()
		slowtest.Gate(t, "the Odin toolchain (odin test)")
		odinBinary(t)
		runIntBitsNegativeControl(t)
	})
}

const syntheticSignedBits = `package t

type SignedBits
{
    s8  int8
    s16 int16
    s32 int32
    s64 int64
    u8v uint8
    u64v uint64
    flag bool
}
`

func writeSynthetic(t *testing.T, src string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "Signed.schema")
	if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil && strings.Contains(string(data), "module github.com/mas-bandwidth/schema/v3") {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no schema go.mod above the working directory")
		}
		dir = parent
	}
}

func loadOdinUnit(t *testing.T, paths ...string) *ir.Unit {
	t.Helper()
	var sources []check.SourceFile
	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		if info.IsDir() {
			entries, err := os.ReadDir(p)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range entries {
				if !e.IsDir() && strings.HasSuffix(e.Name(), ".schema") {
					names = append(names, filepath.Join(p, e.Name()))
				}
			}
		} else {
			names = append(names, p)
		}
		for _, name := range names {
			data, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			tree, perrs := parser.Parse(name, data)
			if len(perrs) > 0 {
				t.Fatalf("parse %s: %v", name, perrs[0])
			}
			sources = append(sources, check.SourceFile{
				Path: name, Name: filepath.Base(name),
				Base:  strings.TrimSuffix(filepath.Base(name), ".schema"),
				Bytes: data, AST: tree,
			})
		}
	}
	u, errs := check.Unit(sources)
	if len(errs) > 0 {
		t.Fatalf("check %v: %v", paths, errs[0])
	}
	return u
}

func mustContain(t *testing.T, text string, subs ...string) {
	t.Helper()
	for _, sub := range subs {
		if !strings.Contains(text, sub) {
			t.Errorf("generated Odin is missing %q", sub)
		}
	}
}

func mustNotContain(t *testing.T, text, sub string) {
	t.Helper()
	if strings.Contains(text, sub) {
		t.Errorf("generated Odin must not contain %q", sub)
	}
}

// odinBinary resolves the leg's toolchain: $ODIN, then the odin on PATH. A
// bench without one skips (unless the corpus promise is set, in which case the
// absence fails by name).
func odinBinary(t *testing.T) string {
	t.Helper()
	if env := os.Getenv("ODIN"); env != "" {
		if _, err := os.Stat(env); err == nil {
			return env
		}
		if bin, err := exec.LookPath(env); err == nil {
			return bin
		}
	}
	if bin, err := exec.LookPath("odin"); err == nil {
		return bin
	}
	if os.Getenv("SCHEMA_REQUIRE_CORPUS") != "" {
		t.Fatalf("SCHEMA_REQUIRE_CORPUS is set and no odin is on this bench")
	}
	t.Skip("no odin: put it on PATH (the toolchain gate is owed — docs/PORT-ODIN.md)")
	return ""
}

// runIntBitsWire writes the runtime, the generated int-bits surface and the
// round-trip drivers into a fresh directory and runs odin test over each.
func runIntBitsWire(t *testing.T) {
	t.Helper()
	root := repoRoot(t)
	example := loadOdinUnit(t, filepath.Join(root, "examples"))
	if err := emitIntBits(example); err != nil {
		t.Fatal(err)
	}
	bench := loadOdinUnit(t, filepath.Join(root, "bench", "corpus", "Bench.schema"))
	if err := emitIntBits(bench); err != nil {
		t.Fatal(err)
	}
	probebits, err := os.ReadFile(filepath.Join(root, "testdata", "wire", "probebits.bin"))
	if err != nil {
		t.Fatal(err)
	}
	benchbits, err := os.ReadFile(filepath.Join(root, "testdata", "wire", "bench_bits.bin"))
	if err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	copyRuntime(t, dir)
	writeFile(t, filepath.Join(dir, "example", "Wire.odin"), intBitsFiles["Wire.odin"])
	writeFile(t, filepath.Join(dir, "bench", "Bench.odin"), intBitsFiles["Bench.odin"])
	writeFile(t, filepath.Join(dir, "example", "p02_test.odin"),
		[]byte(probeBitsDriver("example", "ProbeBits", probebits)))
	writeFile(t, filepath.Join(dir, "bench", "p02_test.odin"),
		[]byte(benchBitsDriver("bench", "BenchBits", benchbits)))

	Run(t, dir, "example")
	Run(t, dir, "bench")
	Run(t, dir, "runtime")
}

// runIntBitsNegativeControl truncates probebits by one byte in a temp copy and
// requires the read to refuse.
func runIntBitsNegativeControl(t *testing.T) {
	t.Helper()
	root := repoRoot(t)
	example := loadOdinUnit(t, filepath.Join(root, "examples"))
	if err := emitIntBits(example); err != nil {
		t.Fatal(err)
	}
	probebits, err := os.ReadFile(filepath.Join(root, "testdata", "wire", "probebits.bin"))
	if err != nil {
		t.Fatal(err)
	}
	truncated := append([]byte(nil), probebits[:len(probebits)-1]...)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "probebits-truncated.bin"), truncated, 0o600); err != nil {
		t.Fatal(err)
	}
	copyRuntime(t, dir)
	writeFile(t, filepath.Join(dir, "example", "Wire.odin"), intBitsFiles["Wire.odin"])
	writeFile(t, filepath.Join(dir, "example", "p02_test.odin"),
		[]byte(probeBitsTruncationDriver("example", "ProbeBits", truncated)))
	Run(t, dir, "example")
}

func copyRuntime(t *testing.T, dir string) {
	t.Helper()
	root := repoRoot(t)
	entries, err := os.ReadDir(filepath.Join(root, "internal", "codegen", "odin", "runtime"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".odin") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, "internal", "codegen", "odin", "runtime", e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(dir, "runtime", e.Name()), data)
	}
}

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

// odinBytesLiteral renders a []u8 literal carrying the pinned bytes.
func odinBytesLiteral(data []byte) string {
	var b strings.Builder
	b.WriteString("[]u8{")
	for i, by := range data {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "0x%02x", by)
	}
	b.WriteString("}")
	return b.String()
}

// probeBitsDriver renders the ProbeBits round-trip: write the pinned value,
// require the golden bytes, decode, require the fields, re-encode
// byte-identical, then refuse a value above a declared width and a truncated
// final byte.
func probeBitsDriver(pkg, typ string, golden []byte) string {
	return fmt.Sprintf(`package %[1]s

import "core:testing"
import "schema_runtime"

@(test)
p02_probe_bits :: proc(t: ^testing.T) {
	value := %[2]s{
		small = 0x1ff,
		boundary = 0x1ffffffff,
		wide = 0xfedcba9876543210,
		sensor = 4294967295,
		nonce = 18446744073709551615,
	}
	golden := %[3]s

	buf: [64]u8
	w := schema_runtime.write_stream_init(buf[:])
	testing.expect(t, write_probe_bits(&w, value) == .None)
	schema_runtime.flush_writer(&w)
	n := schema_runtime.bytes_written(&w)
	testing.expect(t, n == len(golden))
	for i in 0..<n {
		testing.expectf(t, buf[i] == golden[i], "byte %%d", i)
	}

	r := schema_runtime.Read_Stream{data = buf[:], num_bytes = n}
	out := %[2]s{}
	testing.expect(t, read_probe_bits(&r, &out) == .None)
	testing.expect(t, out == value)
	testing.expect(t, schema_runtime.stream_end(&r) == .None)

	buf2: [64]u8
	w2 := schema_runtime.write_stream_init(buf2[:])
	testing.expect(t, write_probe_bits(&w2, out) == .None)
	schema_runtime.flush_writer(&w2)
	testing.expect(t, schema_runtime.bytes_written(&w2) == n)
	for i in 0..<n {
		testing.expectf(t, buf2[i] == golden[i], "re-encode byte %%d", i)
	}

	bad := value
	bad.small = 512
	w3 := schema_runtime.write_stream_init(buf[:])
	testing.expect(t, write_probe_bits(&w3, bad) == .Out_Of_Range)

	trunc := golden[:len(golden)-1]
	r2 := schema_runtime.Read_Stream{data = trunc, num_bytes = len(trunc)}
	out2 := %[2]s{}
	testing.expect(t, read_probe_bits(&r2, &out2) != .None)
}
`, pkg, typ, odinBytesLiteral(golden))
}

// benchBitsDriver renders the BenchBits round-trip against its golden.
func benchBitsDriver(pkg, typ string, golden []byte) string {
	return fmt.Sprintf(`package %[1]s

import "core:testing"
import "schema_runtime"

@(test)
p02_bench_bits :: proc(t: ^testing.T) {
	value := %[2]s{
		b7 = 97,
		b13 = 5000,
		b23 = 1234567,
		b3 = 5,
		b32 = 0xdeadbeef,
		b11 = 1024,
		b19 = 333333,
		b48 = 0xfedcba987654,
	}
	golden := %[3]s

	buf: [64]u8
	w := schema_runtime.write_stream_init(buf[:])
	testing.expect(t, write_bench_bits(&w, value) == .None)
	schema_runtime.flush_writer(&w)
	n := schema_runtime.bytes_written(&w)
	testing.expect(t, n == len(golden))
	for i in 0..<n {
		testing.expectf(t, buf[i] == golden[i], "byte %%d", i)
	}

	r := schema_runtime.Read_Stream{data = buf[:], num_bytes = n}
	out := %[2]s{}
	testing.expect(t, read_bench_bits(&r, &out) == .None)
	testing.expect(t, out == value)
	testing.expect(t, schema_runtime.stream_end(&r) == .None)

	buf2: [64]u8
	w2 := schema_runtime.write_stream_init(buf2[:])
	testing.expect(t, write_bench_bits(&w2, out) == .None)
	schema_runtime.flush_writer(&w2)
	testing.expect(t, schema_runtime.bytes_written(&w2) == n)
	for i in 0..<n {
		testing.expectf(t, buf2[i] == golden[i], "re-encode byte %%d", i)
	}

	bad := value
	bad.b7 = 128
	w3 := schema_runtime.write_stream_init(buf[:])
	testing.expect(t, write_bench_bits(&w3, bad) == .Out_Of_Range)
}
`, pkg, typ, odinBytesLiteral(golden))
}

// probeBitsTruncationDriver renders the negative-control read: the golden cut
// one byte short must refuse, never zero-fill.
func probeBitsTruncationDriver(pkg, typ string, truncated []byte) string {
	return fmt.Sprintf(`package %[1]s

import "core:testing"
import "schema_runtime"

@(test)
p02_truncation :: proc(t: ^testing.T) {
	trunc := %[3]s

	r := schema_runtime.Read_Stream{data = trunc, num_bytes = len(trunc)}
	out := %[2]s{}
	testing.expect(t, read_probe_bits(&r, &out) != .None)
}
`, pkg, typ, odinBytesLiteral(truncated))
}
