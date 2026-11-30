//go:build schema_leg_java2

package java2

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mas-bandwidth/schema/v3/ir"
)

// java2run compiles the given Java 21 main source together with the java2
// runtime (runtime.go) in a fresh t.TempDir() and runs it with the JVM,
// returning the program's combined output. It never skips: a javac or java
// failure is a test failure. The whole build+run is bounded by a 60s timeout.
func java2run(t *testing.T, mainSrc string, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	dir := t.TempDir()
	srcDir := filepath.Join(dir, "src")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatalf("mkdir src: %v", err)
	}
	for name, content := range runtimeFiles() {
		writeTestFile(t, srcDir, name, content)
	}
	writeTestFile(t, srcDir, "Main.java", mainSrc)

	var javaFiles []string
	err := filepath.WalkDir(srcDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(path, ".java") {
			javaFiles = append(javaFiles, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk java sources: %v", err)
	}

	classesDir := filepath.Join(dir, "classes")
	if err := os.MkdirAll(classesDir, 0o755); err != nil {
		t.Fatalf("mkdir classes: %v", err)
	}

	javacArgs := append([]string{"--release", "21", "-d", classesDir}, javaFiles...)
	javac := exec.CommandContext(ctx, "javac", javacArgs...)
	if out, err := javac.CombinedOutput(); err != nil {
		t.Fatalf("javac failed: %v\n%s", err, out)
	}

	run := exec.CommandContext(ctx, "java", append([]string{"-cp", classesDir, "Main"}, args...)...)
	out, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("java failed: %v\n%s", err, out)
	}
	return string(out)
}

func writeTestFile(t *testing.T, srcDir, name, content string) {
	t.Helper()
	p := filepath.Join(srcDir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", filepath.Dir(p), err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

func fixturePath(t *testing.T, rel ...string) string {
	t.Helper()
	p := filepath.Join(append([]string{"..", "..", "..", "testdata"}, rel...)...)
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("fixture %s missing: %v", p, err)
	}
	return p
}

func fixtureBytes(t *testing.T, rel ...string) []byte {
	t.Helper()
	b, err := os.ReadFile(fixturePath(t, rel...))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return b
}

func fixtureBits(t *testing.T, rel ...string) int {
	t.Helper()
	n, err := strconv.Atoi(strings.TrimSpace(string(fixtureBytes(t, rel...))))
	if err != nil {
		t.Fatalf("parse bit count: %v", err)
	}
	return n
}

const hexUtilSrc = `
static byte[] hexDecode(String s) {
    int n = s.length() / 2;
    byte[] out = new byte[n];
    for (int i = 0; i < n; i++) {
        out[i] = (byte) Integer.parseInt(s.substring(i * 2, i * 2 + 2), 16);
    }
    return out;
}

static String hexEncode(byte[] b) {
    StringBuilder sb = new StringBuilder(b.length * 2);
    for (byte x : b) {
        sb.append(String.format("%02x", x & 0xFF));
    }
    return sb.toString();
}
`

// TestProbeBitsRoundTrip proves the packet bit primitives — putBits/getBits,
// the low-32-first grouping of widths above 32, and 64-bit little-endian
// words — against the committed golden: read every ProbeBits field and write
// it back; the bytes and the logical bit count must be identical.
func TestProbeBitsRoundTrip(t *testing.T) {
	bin := fixtureBytes(t, "wire", "probebits.bin")
	bits := fixtureBits(t, "wire", "probebits.bits")

	mainSrc := `import schema.BitReader;
import schema.BitWriter;

public class Main {
    public static void main(String[] args) {
        byte[] bin = hexDecode(args[0]);
        int bits = Integer.parseInt(args[1]);
        BitReader r = BitReader.of(bin);
        long small = r.getBits(9);
        long boundary = r.getValue(33);
        long wide = r.getValue(64);
        long sensor = r.getBits(32);
        long nonce = r.getValue(64);
        if (r.bitsRead() != bits) {
            throw new RuntimeException("logical bit count " + r.bitsRead() + " != " + bits);
        }
        r.finish();
        BitWriter w = new BitWriter(((bits + 63) / 64) * 8);
        w.putBits(small, 9);
        w.putValue(boundary, 33);
        w.putValue(wide, 64);
        w.putBits(sensor, 32);
        w.putValue(nonce, 64);
        if (w.bitsWritten() != bits) {
            throw new RuntimeException("written bit count " + w.bitsWritten() + " != " + bits);
        }
        System.out.println(hexEncode(w.finish()));
    }
` + hexUtilSrc + `
}
`

	got := strings.TrimSpace(java2run(t, mainSrc, hexOf(bin), strconv.Itoa(bits)))
	if got != hexOf(bin) {
		t.Fatalf("probebits round-trip mismatch:\n got %s\nwant %s", got, hexOf(bin))
	}
}

// TestPacketEnd proves the packet end rule (docs/PACKET-WIRE-ALGORITHM.md §3
// END): exact is accepted, trailing (a whole byte left) and padding (nonzero
// final-byte unused bits) are refused.
func TestPacketEnd(t *testing.T) {
	mainSrc := `import schema.BitReader;

public class Main {
    public static void main(String[] args) {
        for (String arg : args) {
            BitReader r = BitReader.of(hexDecode(arg));
            long v = r.getBits(3);
            try {
                r.finish();
                System.out.println("ACCEPT " + v);
            } catch (schema.Refused e) {
                System.out.println("REFUSED");
            }
        }
    }
` + hexUtilSrc + `
}
`

	exact := fixtureBytes(t, "wire", "packet-end", "exact.bin")
	padding := fixtureBytes(t, "wire", "packet-end", "padding.bin")
	trailing := fixtureBytes(t, "wire", "packet-end", "trailing.bin")

	out := java2run(t, mainSrc, hexOf(exact), hexOf(padding), hexOf(trailing))
	lines := strings.Fields(out)
	want := []string{"ACCEPT", "3", "REFUSED", "REFUSED"}
	if len(lines) != len(want) {
		t.Fatalf("packet-end verdicts %q, want %q", lines, want)
	}
	for i := range want {
		if lines[i] != want[i] {
			t.Fatalf("packet-end verdict[%d] = %q, want %q (out %q)", i, lines[i], want[i], out)
		}
	}
}

// TestLeb128Refusals proves canonical unsigned LEB128 (docs/SPEC-TABLES.md §3):
// non-minimal and overflowing encodings refuse, and the one canonical spelling
// round-trips.
func TestLeb128Refusals(t *testing.T) {
	mainSrc := `public class Main {
    public static void main(String[] args) {
        expectRefused(new byte[]{(byte) 0x80, 0x00});        // non-minimal zero
        expectRefused(new byte[]{(byte) 0xFF, 0x00});        // non-minimal 127
        byte[] eleven = new byte[11];
        for (int i = 0; i < 11; i++) eleven[i] = (byte) 0x80;
        expectRefused(eleven);                               // past ten bytes
        byte[] tenth = new byte[10];
        for (int i = 0; i < 10; i++) tenth[i] = (byte) 0x80;
        tenth[9] = 0x02;                                     // tenth byte above the 64th value bit
        expectRefused(tenth);
        expectRefused(new byte[]{(byte) 0x80});              // truncated

        check(0, new byte[]{0x00});
        check(127, new byte[]{0x7F});
        check(128, new byte[]{(byte) 0x80, 0x01});
        check(300, new byte[]{(byte) 0xAC, 0x02});
        check(0xFFFFFFFFL, new byte[]{(byte) 0xFF, (byte) 0xFF, (byte) 0xFF, (byte) 0xFF, 0x0F});
        check(Long.MAX_VALUE, new byte[]{(byte) 0xFF, (byte) 0xFF, (byte) 0xFF, (byte) 0xFF, (byte) 0xFF, (byte) 0xFF, (byte) 0xFF, (byte) 0xFF, 0x7F});

        System.out.println("OK");
    }

    static void expectRefused(byte[] b) {
        try {
            schema.Leb128.decode(b, new int[]{0});
            throw new RuntimeException("accepted malformed leb128");
        } catch (schema.Refused expected) {
        }
    }

    static void check(long value, byte[] expected) {
        byte[] enc = schema.Leb128.encode(value);
        if (!java.util.Arrays.equals(enc, expected)) {
            throw new RuntimeException("encode mismatch for " + value);
        }
        long got = schema.Leb128.decode(enc, new int[]{0});
        if (got != value) {
            throw new RuntimeException("decode mismatch: " + got + " != " + value);
        }
    }
}
`

	if got := strings.TrimSpace(java2run(t, mainSrc)); got != "OK" {
		t.Fatalf("leb128 refusals failed: %q", got)
	}
}

// TestUtf8LoneSurrogateRefusal proves strict UTF-8 (Unicode Table 3-7,
// docs/PACKET-WIRE-ALGORITHM.md §3.6): a lone surrogate, an overlong form and
// 0xFF refuse; valid text passes.
func TestUtf8LoneSurrogateRefusal(t *testing.T) {
	mainSrc := `public class Main {
    public static void main(String[] args) {
        expectRefused(new byte[]{(byte) 0xED, (byte) 0xA0, (byte) 0x80}); // lone surrogate U+D800
        expectRefused(new byte[]{(byte) 0xC0, (byte) 0xAF});             // overlong '/'
        expectRefused(new byte[]{(byte) 0xE0, (byte) 0x80, (byte) 0x80}); // overlong 3-byte
        expectRefused(new byte[]{(byte) 0xF4, (byte) 0x90, (byte) 0x80, (byte) 0x80}); // > U+10FFFF
        expectRefused(new byte[]{(byte) 0xFF});                           // never valid
        expectRefused(new byte[]{(byte) 0xC2});                           // truncated 2-byte

        schema.Utf8.check("hello".getBytes(java.nio.charset.StandardCharsets.UTF_8));
        schema.Utf8.check("héllo".getBytes(java.nio.charset.StandardCharsets.UTF_8));
        schema.Utf8.check("emoji 🙂".getBytes(java.nio.charset.StandardCharsets.UTF_8));

        System.out.println("OK");
    }

    static void expectRefused(byte[] b) {
        try {
            schema.Utf8.check(b);
            throw new RuntimeException("accepted ill-formed UTF-8");
        } catch (schema.Refused expected) {
        }
    }
}
`

	if got := strings.TrimSpace(java2run(t, mainSrc)); got != "OK" {
		t.Fatalf("utf8 refusals failed: %q", got)
	}
}

// TestEmptyScalarPacketRoundTrip proves the basic packet scalar support: an
// empty body costs zero bits, and bool + the bare uint8..uint64 widths (plus a
// finite float32) round-trip. A non-finite float is refused on write.
func TestEmptyScalarPacketRoundTrip(t *testing.T) {
	mainSrc := `import schema.BitReader;
import schema.BitWriter;

public class Main {
    public static void main(String[] args) {
        BitWriter empty = new BitWriter(8);
        byte[] emptyBytes = empty.finish();
        if (emptyBytes.length != 0) {
            throw new RuntimeException("empty packet wrote " + emptyBytes.length + " bytes");
        }
        BitReader.of(emptyBytes).finish();

        BitWriter w = new BitWriter(64);
        w.putBits(1, 1);                      // bool true
        w.putValue(0x12, 8);                  // uint8
        w.putValue(0x3456, 16);               // uint16
        w.putValue(0x789ABCDE, 32);           // uint32
        w.putValue(0x1122334455667788L, 64);  // uint64
        w.putFloat32(1.5f);                   // finite float32

        BitWriter bad = new BitWriter(8);
        try {
            bad.putFloat32(Float.NaN);
            throw new RuntimeException("accepted non-finite float32");
        } catch (schema.InvalidValue expected) {
        }

        byte[] out = w.finish();
        BitReader r = BitReader.of(out);
        if (r.getBits(1) != 1) throw new RuntimeException("bool");
        if (r.getValue(8) != 0x12) throw new RuntimeException("u8");
        if (r.getValue(16) != 0x3456) throw new RuntimeException("u16");
        if (r.getValue(32) != 0x789ABCDEL) throw new RuntimeException("u32");
        if (r.getValue(64) != 0x1122334455667788L) throw new RuntimeException("u64");
        if (r.getFloat32() != 1.5f) throw new RuntimeException("f32");
        r.finish();

        System.out.println("OK");
    }
}
`

	if got := strings.TrimSpace(java2run(t, mainSrc)); got != "OK" {
		t.Fatalf("scalar packet round-trip failed: %q", got)
	}
}

// TestEmptyForm1TableRoundTrip proves the Form-1 frame core (docs/SPEC-TABLES.md
// §3): the form byte, the root body ending at its zero reference, and the
// trailing id table. An empty table is the ten bytes 01 00 00 00 00 00 00 00
// 00 00; a single bare uint64 field rides under kind 9 and round-trips through
// the id table (fnv1a64 identity).
func TestEmptyForm1TableRoundTrip(t *testing.T) {
	mainSrc := `import java.io.ByteArrayOutputStream;
import java.util.Arrays;

public class Main {
    public static void main(String[] args) {
        byte[] expected = {0x01, 0x00, 0, 0, 0, 0, 0, 0, 0, 0};
        byte[] wire = saveEmpty();
        if (!Arrays.equals(wire, expected)) {
            throw new RuntimeException("empty save mismatch: " + hex(wire));
        }
        loadEmpty(wire);

        long value = 0x1122334455667788L;
        byte[] scalar = saveScalar(value);
        if (loadScalar(scalar) != value) {
            throw new RuntimeException("scalar table round-trip mismatch");
        }

        System.out.println("OK");
    }

    static byte[] saveEmpty() {
        ByteArrayOutputStream b = new ByteArrayOutputStream();
        b.write(0x01);             // form byte
        b.write(0x00);             // root body: the zero reference terminator
        writeLE64(b, 0);           // id table entry count
        return b.toByteArray();
    }

    static void loadEmpty(byte[] wire) {
        if (wire[0] != 0x01) {
            throw new RuntimeException("form byte");
        }
        int[] pos = new int[]{1};
        long ref = schema.Leb128.decode(wire, pos);
        if (ref != 0) {
            throw new RuntimeException("empty body did not terminate");
        }
        schema.IdTable idt = schema.IdTable.read(wire);
        if (idt.count() != 0) {
            throw new RuntimeException("empty id table has " + idt.count() + " entries");
        }
        schema.LoadReport report = new schema.LoadReport();
        if (!report.ok()) {
            throw new RuntimeException("load report not ok");
        }
    }

    static byte[] saveScalar(long value) {
        ByteArrayOutputStream b = new ByteArrayOutputStream();
        b.write(0x01);                    // form byte
        byte[] ref = schema.Leb128.encode(1); // reference 1: the first id-table entry
        b.write(ref, 0, ref.length);
        b.write(9);                       // kind u64
        writeLE64(b, value);
        b.write(0x00);             // terminator
        writeLE64(b, schema.Fnv.hash("value")); // the id table's one entry
        writeLE64(b, 1);           // entry count: the final eight bytes
        return b.toByteArray();
    }

    static long loadScalar(byte[] wire) {
        if (wire[0] != 0x01) {
            throw new RuntimeException("form byte");
        }
        int[] pos = new int[]{1};
        if (schema.Leb128.decode(wire, pos) != 1) {
            throw new RuntimeException("field reference");
        }
        if ((wire[pos[0]++] & 0xFF) != 9) {
            throw new RuntimeException("field kind");
        }
        long v = readLE64(wire, pos[0]);
        pos[0] += 8;
        if (schema.Leb128.decode(wire, pos) != 0) {
            throw new RuntimeException("terminator");
        }
        schema.IdTable idt = schema.IdTable.read(wire);
        if (idt.count() != 1 || idt.idAt(1) != schema.Fnv.hash("value")) {
            throw new RuntimeException("id table");
        }
        return v;
    }

    static void writeLE64(ByteArrayOutputStream b, long v) {
        for (int i = 0; i < 8; i++) {
            b.write((int) (v >>> (8 * i)) & 0xFF);
        }
    }

    static long readLE64(byte[] b, int off) {
        long v = 0;
        for (int i = 0; i < 8; i++) {
            v |= (long) (b[off + i] & 0xFF) << (8 * i);
        }
        return v;
    }

    static String hex(byte[] b) {
        StringBuilder sb = new StringBuilder();
        for (byte x : b) {
            sb.append(String.format("%02x", x & 0xFF));
        }
        return sb.toString();
    }
}
`

	if got := strings.TrimSpace(java2run(t, mainSrc)); got != "OK" {
		t.Fatalf("empty form-1 table round-trip failed: %q", got)
	}
}

// TestNegativeControlNonzeroPaddingRefusal is the negative control: a valid
// three-bit packet (value 3, byte 0x03) is mutated in the temp dir to set the
// final byte's unused bits, and the reader must refuse it — proof that the
// padding check actually fires and is not a no-op.
func TestNegativeControlNonzeroPaddingRefusal(t *testing.T) {
	mainSrc := `import schema.BitReader;

public class Main {
    public static void main(String[] args) {
        byte[] valid = hexDecode(args[0]);
        byte[] mutated = valid.clone();
        mutated[0] = (byte) (mutated[0] | 0x08); // set an unused padding bit

        BitReader good = BitReader.of(valid);
        good.getBits(3);
        good.finish(); // must be accepted

        BitReader bad = BitReader.of(mutated);
        bad.getBits(3);
        try {
            bad.finish();
            throw new RuntimeException("mutated padding was accepted");
        } catch (schema.Refused expected) {
        }

        System.out.println("OK");
    }
` + hexUtilSrc + `
}
`

	exact := fixtureBytes(t, "wire", "packet-end", "exact.bin")
	if got := strings.TrimSpace(java2run(t, mainSrc, hexOf(exact))); got != "OK" {
		t.Fatalf("negative control failed: %q", got)
	}
}

// TestGenerateSkeleton pins the emitter skeleton: a table-free unit generates
// one .java per schema file, deterministic, naming the package and protocol id.
func TestGenerateSkeleton(t *testing.T) {
	u := &ir.Unit{
		Package:    "hello",
		ProtocolId: 0x11,
		Files:      []*ir.File{{Base: "Hello"}},
	}
	files, err := Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := files["Hello.java"]
	if !ok {
		t.Fatalf("Generate omitted Hello.java; emitted %v", keysOf(files))
	}
	text := string(got)
	for _, want := range []string{
		"Code generated by the schema compiler from Hello.schema",
		"package hello;",
		"PROTOCOL_ID",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
	again, err := Generate(u)
	if err != nil {
		t.Fatal(err)
	}
	if string(again["Hello.java"]) != text {
		t.Errorf("Generate is not deterministic")
	}
}

func keysOf(m map[string][]byte) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func hexOf(b []byte) string {
	return fmt.Sprintf("%x", b)
}
