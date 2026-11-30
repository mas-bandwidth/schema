//go:build schema_leg_rust2

package rust2

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// foundationHarness is the Rust 2021 test harness the foundation oracle
// compiles beside the runtime. It proves the runtime against the wire
// fixtures in testdata/wire and against the negative control.
const foundationHarness = `mod runtime;

use runtime::*;

const PROBEBITS: &[u8] = include_bytes!("probebits.bin");
const PROBEBITS_BITS: &str = include_str!("probebits.bits");
const EXACT: &[u8] = include_bytes!("exact.bin");
const PADDING: &[u8] = include_bytes!("padding.bin");
const TRAILING: &[u8] = include_bytes!("trailing.bin");

#[test]
fn probebits_roundtrip() {
    let want_bits: u64 = PROBEBITS_BITS.trim().parse().expect("bits file");
    assert_eq!(want_bits, 202);

    let mut r = BitReader::new(PROBEBITS);
    let small = r.get_bits(9).unwrap();
    let boundary = r.get_value(33).unwrap();
    let wide = r.get_value(64).unwrap();
    let sensor = r.get_bits(32).unwrap();
    let nonce = r.get_value(64).unwrap();
    assert_eq!(r.bits_read(), 202);
    r.finish().unwrap();

    let mut w = BitWriter::with_capacity(PROBEBITS.len());
    w.put_bits(small, 9).unwrap();
    w.put_value(boundary, 33).unwrap();
    w.put_value(wide, 64).unwrap();
    w.put_bits(sensor, 32).unwrap();
    w.put_value(nonce, 64).unwrap();
    assert_eq!(w.finish(), PROBEBITS);
}

#[test]
fn packet_end_exact() {
    let mut r = BitReader::new(EXACT);
    assert_eq!(r.get_bits(3).unwrap(), 3);
    assert_eq!(r.bits_read(), 3);
    r.finish().unwrap();
}

#[test]
fn packet_end_padding() {
    let mut r = BitReader::new(PADDING);
    assert_eq!(r.get_bits(3).unwrap(), 3);
    assert_eq!(r.finish(), Err(Refusal::NonZeroTailPadding));
}

#[test]
fn packet_end_trailing() {
    let mut r = BitReader::new(TRAILING);
    assert_eq!(r.get_bits(3).unwrap(), 3);
    assert_eq!(r.finish(), Err(Refusal::TrailingBytes));
}

#[test]
fn leb128_nonminimal_refused() {
    let mut p = 0;
    assert_eq!(read_leb128(&[0x00], &mut p), Ok(0));
    assert_eq!(p, 1);

    let mut p = 0;
    assert_eq!(read_leb128(&[0x80, 0x00], &mut p), Err(Refusal::LebNonMinimal));

    let mut p = 0;
    assert_eq!(read_leb128(&[0x81, 0x00], &mut p), Err(Refusal::LebNonMinimal));
}

#[test]
fn leb128_overflow_refused() {
    // Ten bytes, the tenth carrying a bit above the 64th value bit.
    let mut over = vec![0xFFu8; 9];
    over.push(0x02);
    let mut p = 0;
    assert_eq!(read_leb128(&over, &mut p), Err(Refusal::LebOverflow));

    // A canonical ten-byte maximum u64 is accepted.
    let mut max = vec![0xFFu8; 9];
    max.push(0x01);
    let mut p = 0;
    assert_eq!(read_leb128(&max, &mut p), Ok(u64::MAX));
}

#[test]
fn utf8_lone_surrogate_refused() {
    // U+D800 encoded as ED A0 80 is a surrogate, never valid UTF-8.
    assert_eq!(check_utf8(&[0xED, 0xA0, 0x80]), Err(Refusal::BadUtf8));
    assert_eq!(check_string(&[0xED, 0xA0, 0x80]), Err(Refusal::BadUtf8));
    // Overlong and above-U+10FFFF also refuse.
    assert_eq!(check_utf8(&[0xC0, 0xAF]), Err(Refusal::BadUtf8));
    assert_eq!(check_utf8(&[0xF4, 0x90, 0x80, 0x80]), Err(Refusal::BadUtf8));
    assert_eq!(check_utf8(&[0xFE]), Err(Refusal::BadUtf8));
    // Interior null is its own refusal, and well-formed text passes.
    assert_eq!(check_string(&[0x00]), Err(Refusal::InteriorNull));
    assert_eq!(check_utf8("héllo".as_bytes()), Ok(()));
}

#[test]
fn empty_packet_roundtrip() {
    let w = BitWriter::with_capacity(0);
    let out = w.finish();
    assert!(out.is_empty());

    let mut r = BitReader::new(&out);
    r.finish().unwrap();
    assert_eq!(r.bits_read(), 0);
}

#[test]
fn scalar_packet_roundtrip() {
    let mut w = BitWriter::with_capacity(8);
    w.put_value(0xAB, 8).unwrap();
    let out = w.finish();
    assert_eq!(out, vec![0xAB]);

    let mut r = BitReader::new(&out);
    assert_eq!(r.get_value(8).unwrap(), 0xAB);
    r.finish().unwrap();
    assert_eq!(r.bits_read(), 8);
}

#[test]
fn empty_form1_table_roundtrip() {
    let bytes = write_form1_empty();
    assert_eq!(bytes, vec![1, 0, 0, 0, 0, 0, 0, 0, 0, 0]);

    let report = read_form1(&bytes).unwrap();
    assert!(!report.refused);
    assert!(report.reason.is_none());
}

#[test]
fn negative_control_nonzero_padding() {
    // A valid three-bit packet reads clean.
    let exact = EXACT.to_vec();
    let mut r = BitReader::new(&exact);
    assert_eq!(r.get_bits(3).unwrap(), 3);
    r.finish().unwrap();

    // Mutating the final byte's unused padding must refuse.
    let mut bad = exact.clone();
    bad[0] = 0xFB;
    let mut r2 = BitReader::new(&bad);
    assert_eq!(r2.get_bits(3).unwrap(), 3);
    assert_eq!(r2.finish(), Err(Refusal::NonZeroTailPadding));
}
`

// repoRoot walks up from the test's working directory to the repository root
// (the directory holding go.mod), so the fixture paths are repo-relative
// whatever directory `go test` was launched from.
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
			t.Fatal("could not locate the repository root")
		}
		dir = parent
	}
}

// slotModuleName maps a slot's hyphenated file name to the underscore module
// identifier the #[path] attribute needs, because hyphens are not valid Rust
// identifiers (slot_p01-const-enum-flags.rs -> slot_p01_const_enum_flags).
func slotModuleName(slot string) string {
	return "slot_" + strings.ReplaceAll(slot, "-", "_")
}

// slotStubsSource returns the harness tail that mod-includes every runtime
// slot stub under its #[path] file name and proves each one is present and
// names its slot. It is appended to the foundation harness so one rust2run
// compiles the runtime beside all 36 runtime stubs.
func slotStubsSource() string {
	var b strings.Builder
	for _, slot := range SlotNames() {
		fmt.Fprintf(&b, "#[path = \"slot_%s.rs\"] mod %s;\n", slot, slotModuleName(slot))
	}
	b.WriteString("\n#[test]\nfn runtime_slot_stubs_present() {\n")
	for _, slot := range SlotNames() {
		fmt.Fprintf(&b, "    assert_eq!(%s::SLOT, %q);\n", slotModuleName(slot), slot)
	}
	b.WriteString("}\n")
	return b.String()
}

// rust2run writes the runtime, every runtime slot stub and the given Rust 2021
// sources into dir and compiles entry directly with rustc --edition=2021
// --test, then executes the test binary with a 60s timeout. There is no Cargo
// and no registry access; the process inherits the SDK environment the
// done-when sources from $HOME/sdk/env.sh. It never skips when rustc is
// installed.
func rust2run(t *testing.T, dir, entry string, sources map[string]string) {
	t.Helper()
	rustc, err := exec.LookPath("rustc")
	if err != nil {
		t.Skipf("rustc not installed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "runtime.rs"), []byte(runtimeSource), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, slot := range SlotNames() {
		data, err := runtimeStub(slot)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "slot_"+slot+".rs"), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, src := range sources {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	bin := filepath.Join(dir, "foundation_bin")
	cmd := exec.Command(rustc, "--edition=2021", "--test", filepath.Join(dir, entry), "-o", bin)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("rustc failed: %v\n%s", err, out)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	run := exec.CommandContext(ctx, bin)
	run.Dir = dir
	if out, err := run.CombinedOutput(); err != nil {
		t.Fatalf("rust2 foundation binary failed: %v\n%s", err, out)
	}
}

// TestFoundationOracle compiles the runtime beside the Rust foundation
// harness and proves the packet and table frame core against the wire
// fixtures: probebits, the packet-end refusals, canonical LEB128, strict
// UTF-8, empty and scalar packet round-trips, the empty form-1 table, and a
// negative control that mutates the final byte's padding.
func TestFoundationOracle(t *testing.T) {
	dir := t.TempDir()
	root := repoRoot(t)
	for _, f := range []struct{ src, dst string }{
		{"testdata/wire/probebits.bin", "probebits.bin"},
		{"testdata/wire/probebits.bits", "probebits.bits"},
		{"testdata/wire/packet-end/exact.bin", "exact.bin"},
		{"testdata/wire/packet-end/padding.bin", "padding.bin"},
		{"testdata/wire/packet-end/trailing.bin", "trailing.bin"},
	} {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f.src)))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, f.dst), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	harness := foundationHarness + "\n" + slotStubsSource()
	rust2run(t, dir, "foundation.rs", map[string]string{"foundation.rs": harness})
}
