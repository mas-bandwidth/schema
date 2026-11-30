package zig

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// TestSlot_Zig_T04TableStringsBytes runs the slot's runtime surface under zig's
// test runner: the positive round-trip over the tables/stream and tables/blobs
// instances (decode -> verify fields -> re-encode byte-identical) and the
// refusal cases (interior 0x00, overlong UTF-8, length over bound) live in
// runtime/slot_t04-table-strings-bytes.zig.
func TestSlot_Zig_T04TableStringsBytes(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	copyRuntime(t, dir, "packet.zig", "slot_t04-table-strings-bytes.zig")
	writeVector(t, dir, streamVector())
	Run(t, dir, "slot_t04-table-strings-bytes.zig")
}

// TestSlot_Zig_T04TableStringsBytesNegativeControl inserts 0x00 into a used
// string byte of the stream corpus vector in a temp copy and requires the
// decode to refuse: zig test must exit nonzero.
func TestSlot_Zig_T04TableStringsBytesNegativeControl(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	copyRuntime(t, dir, "packet.zig", "slot_t04-table-strings-bytes.zig")
	corrupted := streamVector()
	corrupted[1] = 0x00 // interior null inside "hello"
	writeVector(t, dir, corrupted)
	if _, err := runZigTest(dir); err == nil {
		t.Fatalf("zig test succeeded after inserting 0x00 into the used string bytes; the decode must refuse")
	}
}

// streamVector is the canonical tables/stream wire: string(16) "hello" then
// bytes(8) {de,ad,be,ef}, LSB-first bit packing (docs/SPEC-TABLES.md §3). Byte
// 0 is the length 5 in bits 0..4 plus zero align bits; bytes 1..6 are "hello";
// byte 6 is the bytes(8) length 4 in bits 48..51; bytes 7..10 are de ad be ef.
func streamVector() []byte {
	return []byte{0x05, 0x68, 0x65, 0x6c, 0x6c, 0x6f, 0x04, 0xde, 0xad, 0xbe, 0xef}
}

func copyRuntime(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, name := range names {
		src, err := os.ReadFile(filepath.Join("runtime", name))
		if err != nil {
			t.Fatalf("read runtime/%s: %v", name, err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), src, 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
}

func writeVector(t *testing.T, dir string, v []byte) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, "vector.bin"), v, 0o600); err != nil {
		t.Fatalf("write vector.bin: %v", err)
	}
}

// runZigTest runs the slot's zig test and returns its combined output; it
// reports only the error, so callers can require a refusal (nonzero exit).
func runZigTest(dir string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	script := ". \"$HOME/sdk/env.sh\" 2>/dev/null; exec zig \"$@\""
	cmd := exec.CommandContext(ctx, "sh", "-c", script, "zig", "test", "slot_t04-table-strings-bytes.zig")
	cmd.Dir = dir
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	return string(out), err
}
