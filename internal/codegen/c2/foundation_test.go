//go:build schema_leg_c2

// The foundation oracle suite (docs/PACKET-WIRE-ALGORITHM.md §6,
// docs/SPEC-TABLES.md §3, docs/FIXED-FORM-ALGORITHM.md §1-§4): the c2
// runtime and emitted C11 are compiled with cc and run against the packet and
// table wire fixtures, and the refusals are held. c2run is the runner: it
// compiles the emitted headers/sources plus the runtime in a TempDir and runs
// the result; it never skips when a C compiler is installed.
package c2

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mas-bandwidth/schema/v3/ir"
)

func ccAvailable() bool {
	_, err := exec.LookPath("cc")
	return err == nil
}

// c2run writes files to a TempDir, compiles every .c with cc, and runs the
// test binary. It returns the process stdout and the error (nil on success).
func c2run(t *testing.T, files map[string][]byte, main string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	for name, data := range files {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "main.c"), []byte(main), 0o644); err != nil {
		t.Fatal(err)
	}
	var srcs []string
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".c") {
			srcs = append(srcs, filepath.Join(dir, e.Name()))
		}
	}
	bin := filepath.Join(dir, "test")
	args := append([]string{"-std=c11", "-O1", "-Wall", "-Werror", "-I", dir, "-o", bin}, srcs...)
	out, err := exec.Command("cc", args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("cc failed: %v\n%s", err, out)
	}
	cmd := exec.Command(bin)
	cmd.Dir = dir
	stdout, stderr, err := runWithTimeout(cmd, 60*time.Second)
	if err != nil {
		return string(stdout), fmt.Errorf("test binary failed: %v\n%s%s", err, stdout, stderr)
	}
	return string(stdout), nil
}

func runWithTimeout(cmd *exec.Cmd, d time.Duration) ([]byte, []byte, error) {
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	if err := cmd.Start(); err != nil {
		return nil, nil, err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return out.Bytes(), errb.Bytes(), err
	case <-time.After(d):
		_ = cmd.Process.Kill()
		<-done
		return out.Bytes(), errb.Bytes(), fmt.Errorf("timed out after %s", d)
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no go.mod found above " + dir)
		}
		dir = parent
	}
}

func readFixture(t *testing.T, rel string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), "testdata", "wire", rel))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func cArray(name string, data []byte) string {
	var b strings.Builder
	fmt.Fprintf(&b, "static const uint8_t %s[%d] = {", name, len(data))
	for i, by := range data {
		if i > 0 {
			b.WriteString(",")
		}
		if i%16 == 0 {
			b.WriteString("\n    ")
		}
		fmt.Fprintf(&b, "0x%02x", by)
	}
	b.WriteString("\n};\n")
	return b.String()
}

func foundationUnit() *ir.Unit {
	return &ir.Unit{
		Package:    "foundation",
		ProtocolId: 0x0123456789abcdef,
		Structs: map[string]*ir.Struct{
			"Packet": {Name: "Packet", Fields: []*ir.Field{
				{Name: "flag", Type: ir.FieldType{Kind: ir.TBool}},
				{Name: "count", Type: ir.FieldType{Kind: ir.TInt, Signed: false, Width: 8}},
				{Name: "nonce", Type: ir.FieldType{Kind: ir.TInt, Signed: false, Width: 64}},
			}},
			"Empty": {Name: "Empty"},
		},
		Tables: map[string]*ir.Struct{
			"Thing": {Name: "Thing", IsTable: true},
			"Conf": {Name: "Conf", IsTable: true, Fields: []*ir.Field{
				{Name: "value", Type: ir.FieldType{Kind: ir.TInt, Signed: false, Width: 32}},
			}},
		},
	}
}

func TestFoundationOracle(t *testing.T) {
	if !ccAvailable() {
		t.Skip("no C compiler: cc is not installed")
	}
	probebits := readFixture(t, "probebits.bin")
	exact := readFixture(t, "packet-end/exact.bin")
	padding := readFixture(t, "packet-end/padding.bin")
	trailing := readFixture(t, "packet-end/trailing.bin")

	files, err := Generate(foundationUnit())
	if err != nil {
		t.Fatal(err)
	}

	main := driverSource(probebits, exact, padding, trailing)
	stdout, err := c2run(t, files, main)
	if err != nil {
		t.Fatalf("%s\n--- generated header ---\n%s\n--- generated source ---\n%s",
			err, files["foundation.h"], files["foundation.c"])
	}
	if strings.TrimSpace(stdout) != "ok" {
		t.Fatalf("driver stdout: %q", stdout)
	}
}

func driverSource(probebits, exact, padding, trailing []byte) string {
	var b strings.Builder
	b.WriteString(`#include <stdio.h>
#include <string.h>
#include "foundation.h"

static int failures = 0;

static int fail(const char *what) {
    fprintf(stderr, "FAIL: %s\n", what);
    failures++;
    return 1;
}

`)
	b.WriteString(cArray("probebits", probebits))
	b.WriteString(cArray("packet_exact", exact))
	b.WriteString(cArray("packet_padding", padding))
	b.WriteString(cArray("packet_trailing", trailing))

	b.WriteString(`
static int check_probebits(void) {
    uint8_t buf[` + fmt.Sprintf("%d", len(probebits)) + ` + 8] = {0};
    memcpy(buf, probebits, sizeof(buf) - 8);
    c2_reader r;
    c2_reader_init(&r, buf, sizeof(buf) - 8);
    uint64_t f[5];
    f[0] = c2_get_value(&r, 9);
    f[1] = c2_get_value(&r, 33);
    f[2] = c2_get_value(&r, 64);
    f[3] = c2_get_value(&r, 32);
    f[4] = c2_get_value(&r, 64);
    if (r.failed) return fail("probebits decode refused");
    if (r.bits_read != ` + fmt.Sprintf("%d", 202) + `) return fail("probebits bit count");
    if (!c2_reader_end(&r)) return fail("probebits end refused");
    uint8_t out[32] = {0};
    c2_writer w;
    c2_writer_init(&w, out, 32);
    c2_put_value(&w, f[0], 9);
    c2_put_value(&w, f[1], 33);
    c2_put_value(&w, f[2], 64);
    c2_put_value(&w, f[3], 32);
    c2_put_value(&w, f[4], 64);
    uint64_t n = c2_writer_finish(&w);
    if (n != ` + fmt.Sprintf("%d", len(probebits)) + `) return fail("probebits re-encode length");
    if (memcmp(out, probebits, n) != 0) return fail("probebits re-encode bytes");
    return 0;
}

static int check_packet_end(void) {
    uint8_t buf[16] = {0};
    c2_reader r;

    memcpy(buf, packet_exact, ` + fmt.Sprintf("%d", len(exact)) + `);
    c2_reader_init(&r, buf, ` + fmt.Sprintf("%d", len(exact)) + `);
    if (c2_get_bits(&r, 3) != 3) return fail("exact value");
    if (!c2_reader_end(&r)) return fail("exact accepted");

    memcpy(buf, packet_padding, ` + fmt.Sprintf("%d", len(padding)) + `);
    c2_reader_init(&r, buf, ` + fmt.Sprintf("%d", len(padding)) + `);
    if (c2_get_bits(&r, 3) != 3) return fail("padding value");
    if (c2_reader_end(&r)) return fail("padding must refuse");

    memcpy(buf, packet_trailing, ` + fmt.Sprintf("%d", len(trailing)) + `);
    c2_reader_init(&r, buf, ` + fmt.Sprintf("%d", len(trailing)) + `);
    if (c2_get_bits(&r, 3) != 3) return fail("trailing value");
    if (c2_reader_end(&r)) return fail("trailing must refuse");
    return 0;
}

static int check_leb128(void) {
    uint8_t nonmin[2] = {0x80, 0x00};
    uint64_t pos = 0, out = 0;
    if (c2_uleb128_read(nonmin, 2, &pos, &out) != C2_LEB_NON_MINIMAL)
        return fail("non-minimal LEB128 must refuse");

    uint8_t overflow[10] = {0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80, 0x80};
    pos = 0;
    if (c2_uleb128_read(overflow, 10, &pos, &out) != C2_LEB_OVERFLOW)
        return fail("overflowing LEB128 must refuse");

    uint8_t zero[1] = {0x00};
    pos = 0;
    if (c2_uleb128_read(zero, 1, &pos, &out) != C2_LEB_OK || out != 0 || pos != 1)
        return fail("canonical zero LEB128");

    uint8_t big[3] = {0xE5, 0x8E, 0x26};
    pos = 0;
    if (c2_uleb128_read(big, 3, &pos, &out) != C2_LEB_OK || out != 624485 || pos != 3)
        return fail("canonical LEB128 value");

    uint8_t dst[10];
    int n = c2_uleb128_write(dst, 624485);
    if (n != 3 || memcmp(dst, big, 3) != 0)
        return fail("LEB128 write canonical bytes");
    return 0;
}

static int check_utf8(void) {
    uint8_t surrogate[3] = {0xED, 0xA0, 0x80};
    if (c2_utf8_valid(surrogate, 3)) return fail("lone surrogate must refuse");
    const uint8_t *good = (const uint8_t *)"hello";
    if (!c2_utf8_valid(good, 5)) return fail("ascii must be valid utf8");
    uint8_t overlong[2] = {0xC0, 0xAF};
    if (c2_utf8_valid(overlong, 2)) return fail("overlong must refuse");
    return 0;
}

static int check_scalar_packet(void) {
    uint8_t buf[16] = {0};
    Packet v = {1, 42, UINT64_C(0x0123456789abcdef)};
    c2_writer w;
    c2_writer_init(&w, buf, sizeof(buf));
    Packet_write(&w, &v);
    uint64_t n = c2_writer_finish(&w);
    if (n != 10) return fail("packet size");

    uint8_t rbuf[16 + 8] = {0};
    memcpy(rbuf, buf, n);
    c2_reader r;
    c2_reader_init(&r, rbuf, n);
    Packet v2 = {0, 0, 0};
    if (!Packet_read(&r, &v2)) return fail("packet read");
    if (v2.flag != v.flag || v2.count != v.count || v2.nonce != v.nonce)
        return fail("packet round-trip values");
    return 0;
}

static int check_empty_packet(void) {
    uint8_t buf[8] = {0};
    Empty e = {0};
    c2_writer w;
    c2_writer_init(&w, buf, sizeof(buf));
    Empty_write(&w, &e);
    uint64_t n = c2_writer_finish(&w);
    if (n != 0) return fail("empty packet size");

    c2_reader r;
    c2_reader_init(&r, buf, 0);
    Empty e2 = {0};
    if (!Empty_read(&r, &e2)) return fail("empty packet read");
    return 0;
}

static int check_empty_table(void) {
    uint8_t buf[64] = {0};
    Thing t = {0};
    uint64_t n = Thing_save(&t, buf, sizeof(buf));
    static const uint8_t expect[10] = {1, 0, 0, 0, 0, 0, 0, 0, 0, 0};
    if (n != 10 || memcmp(buf, expect, 10) != 0) return fail("empty table bytes");

    c2_report rp;
    Thing t2 = {0};
    if (!Thing_load(&t2, &rp, buf, n)) return fail("empty table load");
    if (rp.refused) return fail("empty table report refused");
    return 0;
}

static int check_scalar_table(void) {
    uint8_t buf[64] = {0};
    Conf c = {5};
    uint64_t n = Conf_save(&c, buf, sizeof(buf));
    if (n != 24) return fail("scalar table size");

    c2_report rp;
    Conf c2 = {0};
    if (!Conf_load(&c2, &rp, buf, n)) return fail("scalar table load");
    if (c2.value != 5) return fail("scalar table value");

    Conf c3 = {0};
    n = Conf_save(&c3, buf, sizeof(buf));
    if (n != 10) return fail("elided scalar table size");
    Conf c4 = {7};
    if (!Conf_load(&c4, &rp, buf, n)) return fail("elided scalar table load");
    if (c4.value != 0) return fail("elided scalar table default");
    return 0;
}

static int check_negative_control(void) {
    uint8_t buf[` + fmt.Sprintf("%d", len(probebits)) + ` + 8] = {0};
    memcpy(buf, probebits, sizeof(buf) - 8);
    buf[` + fmt.Sprintf("%d", len(probebits)-1) + `] |= 0x40; /* a padding bit */
    c2_reader r;
    c2_reader_init(&r, buf, sizeof(buf) - 8);
    c2_get_value(&r, 9);
    c2_get_value(&r, 33);
    c2_get_value(&r, 64);
    c2_get_value(&r, 32);
    c2_get_value(&r, 64);
    if (r.failed) return fail("negative control decoded fields");
    if (c2_reader_end(&r)) return fail("negative control must refuse nonzero padding");
    return 0;
}

int main(void) {
    check_probebits();
    check_packet_end();
    check_leb128();
    check_utf8();
    check_scalar_packet();
    check_empty_packet();
    check_empty_table();
    check_scalar_table();
    check_negative_control();
    if (failures != 0) {
        fprintf(stderr, "%d failure(s)\n", failures);
        return 1;
    }
    printf("ok\n");
    return 0;
}
`)
	return b.String()
}
