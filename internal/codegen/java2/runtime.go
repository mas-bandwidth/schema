package java2

// runtimeFiles is the java2 runtime: the clean-room packet and table frame
// core, emitted beside the generated sources and compiled by java2run. The
// sources are Java 21, in package `schema`, and are byte-for-byte the same in
// every unit — the runtime is one, the generated code is per unit.

func runtimeFiles() map[string]string {
	return map[string]string{
		"schema/SchemaError.java":  schemaErrorSrc,
		"schema/Refused.java":      refusedSrc,
		"schema/InvalidValue.java": invalidValueSrc,
		"schema/BitWriter.java":    bitWriterSrc,
		"schema/BitReader.java":    bitReaderSrc,
		"schema/Leb128.java":       leb128Src,
		"schema/Utf8.java":         utf8Src,
		"schema/Fnv.java":          fnvSrc,
		"schema/IdTable.java":      idTableSrc,
		"schema/LoadReport.java":   loadReportSrc,
	}
}

const schemaErrorSrc = `package schema;

/** Base class for every schema runtime refusal. */
public class SchemaError extends RuntimeException {
    public SchemaError(String message) {
        super(message);
    }
}
`

const refusedSrc = `package schema;

/** A read-side refusal (docs/SPEC-TABLES.md §4, docs/PACKET-WIRE-ALGORITHM.md
 * §3): untrusted bytes were decoded and something is malformed. The read is
 * terminal and nothing further is decoded. */
public final class Refused extends SchemaError {
    public Refused(String message) {
        super(message);
    }
}
`

const invalidValueSrc = `package schema;

/** A write-side refusal (docs/SPEC-TABLES.md §5.1): a value the declaration
 * does not admit reached a writer. */
public final class InvalidValue extends SchemaError {
    public InvalidValue(String message) {
        super(message);
    }
}
`

const bitWriterSrc = `package schema;

/**
 * The LSB-first packet write stream (docs/PACKET-WIRE-ALGORITHM.md §1). Bits
 * pack low to high into a 64-bit scratch qword; a qword is stored
 * little-endian when it fills. A write buffer is a multiple of 8 bytes.
 */
public final class BitWriter {
    private final byte[] data;
    private long scratch;
    private int scratchBits;
    private long bitsWritten;
    private long wordIndex;

    public BitWriter(int capacity) {
        if (capacity <= 0 || (capacity & 7) != 0) {
            throw new InvalidValue("write buffer capacity must be a positive multiple of 8: " + capacity);
        }
        this.data = new byte[capacity];
    }

    /** putBits writes n bits (n in [1,32]) of value, low bit first. */
    public void putBits(long value, int n) {
        if (n < 1 || n > 32) {
            throw new InvalidValue("putBits width must be in [1,32]: " + n);
        }
        long v = value & mask(n);
        scratch |= v << scratchBits;
        int next = scratchBits + n;
        if (next >= 64) {
            storeWord(wordIndex, scratch);
            wordIndex++;
            scratch = v >>> (64 - scratchBits);
            scratchBits = next - 64;
        } else {
            scratchBits = next;
        }
        bitsWritten += n;
    }

    /** putValue writes n bits (n in [1,64]), the low 32 first (§1.4). */
    public void putValue(long value, int n) {
        if (n <= 32) {
            putBits(value, n);
            return;
        }
        putBits(value, 32);
        putBits(value >>> 32, n - 32);
    }

    /** align zero-pads to the next byte boundary. */
    public void align() {
        int rem = (int) (bitsWritten & 7);
        if (rem != 0) {
            putBits(0, 8 - rem);
        }
    }

    public long bitsWritten() {
        return bitsWritten;
    }

    /** putFloat32 writes a finite float32's IEEE-754 bit pattern, refusing a
     * NaN or an infinity. */
    public void putFloat32(float v) {
        if (!Float.isFinite(v)) {
            throw new InvalidValue("non-finite float32");
        }
        putValue(Float.floatToRawIntBits(v) & 0xFFFFFFFFL, 32);
    }

    /** putFloat64 writes a finite float64's IEEE-754 bit pattern, low dword
     * first, refusing a NaN or an infinity. */
    public void putFloat64(double v) {
        if (!Double.isFinite(v)) {
            throw new InvalidValue("non-finite float64");
        }
        putValue(Double.doubleToRawLongBits(v), 64);
    }

    /** finish flushes the scratch qword and returns the written bytes. */
    public byte[] finish() {
        if (scratchBits != 0) {
            storeWord(wordIndex, scratch);
            wordIndex++;
            scratch = 0;
            scratchBits = 0;
        }
        int n = (int) ((bitsWritten + 7) / 8);
        byte[] out = new byte[n];
        System.arraycopy(data, 0, out, 0, n);
        return out;
    }

    private void storeWord(long index, long value) {
        int off = (int) (index << 3);
        data[off] = (byte) value;
        data[off + 1] = (byte) (value >>> 8);
        data[off + 2] = (byte) (value >>> 16);
        data[off + 3] = (byte) (value >>> 24);
        data[off + 4] = (byte) (value >>> 32);
        data[off + 5] = (byte) (value >>> 40);
        data[off + 6] = (byte) (value >>> 48);
        data[off + 7] = (byte) (value >>> 56);
    }

    private static long mask(int n) {
        if (n >= 64) {
            return -1L;
        }
        return (1L << n) - 1L;
    }
}
`

const bitReaderSrc = `package schema;

/**
 * The LSB-first packet read stream (docs/PACKET-WIRE-ALGORITHM.md §1). The
 * allocation extends at least 8 bytes past the packet; those slack bytes are
 * loaded by the unconditional 64-bit window and never interpreted.
 */
public final class BitReader {
    private final byte[] data;
    private final long numBytes;
    private long bitsRead;

    public BitReader(byte[] data, int numBytes) {
        if (numBytes < 0 || data.length < numBytes + 8) {
            throw new InvalidValue("read allocation must extend 8 bytes past the packet");
        }
        this.data = data;
        this.numBytes = numBytes;
    }

    /** of wraps a packet's own bytes with the 8 bytes of read slack. */
    public static BitReader of(byte[] bytes) {
        byte[] padded = new byte[bytes.length + 8];
        System.arraycopy(bytes, 0, padded, 0, bytes.length);
        return new BitReader(padded, bytes.length);
    }

    /** getBits reads n bits (n in [1,32]), low bit first, refusing exhaustion. */
    public long getBits(int n) {
        if (bitsRead + n > numBytes * 8) {
            throw new Refused("packet read exhaustion");
        }
        int byteOff = (int) (bitsRead >>> 3);
        long window = loadWord(byteOff);
        long out = (window >>> (bitsRead & 7)) & mask(n);
        bitsRead += n;
        return out;
    }

    /** getValue reads n bits (n in [1,64]), the low 32 first (§1.4). */
    public long getValue(int n) {
        if (n <= 32) {
            return getBits(n);
        }
        long lo = getBits(32);
        long hi = getBits(n - 32);
        return (hi << 32) | lo;
    }

    /** align skips to the next byte boundary, refusing nonzero padding. */
    public void align() {
        int rem = (int) (bitsRead & 7);
        if (rem != 0) {
            long v = getBits(8 - rem);
            if (v != 0) {
                throw new Refused("nonzero alignment padding");
            }
        }
    }

    public long bitsRead() {
        return bitsRead;
    }

    /** getFloat32 reads a float32, refusing a NaN or an infinity. */
    public float getFloat32() {
        float v = Float.intBitsToFloat((int) getValue(32));
        if (!Float.isFinite(v)) {
            throw new Refused("non_finite_float");
        }
        return v;
    }

    /** getFloat64 reads a float64, refusing a NaN or an infinity. */
    public double getFloat64() {
        double v = Double.longBitsToDouble(getValue(64));
        if (!Double.isFinite(v)) {
            throw new Refused("non_finite_float");
        }
        return v;
    }

    /** finish holds the end rule (END, §3): no whole byte is left after the
     * object, and the final byte's unused bits are zero. */
    public void finish() {
        long remaining = numBytes * 8 - bitsRead;
        if (remaining >= 8) {
            throw new Refused("whole byte left after the object");
        }
        if (remaining == 0) {
            return;
        }
        if (getBits((int) remaining) != 0) {
            throw new Refused("nonzero unused bits in the final byte");
        }
    }

    private long loadWord(int byteOff) {
        long w = 0;
        for (int i = 0; i < 8; i++) {
            w |= (long) (data[byteOff + i] & 0xFF) << (i << 3);
        }
        return w;
    }

    private static long mask(int n) {
        if (n >= 64) {
            return -1L;
        }
        return (1L << n) - 1L;
    }
}
`

const leb128Src = `package schema;

/**
 * Canonical unsigned LEB128 (docs/SPEC-TABLES.md §3): seven value bits a
 * byte, the low group first, the high bit set on every byte but the last,
 * 64 bits of capability (ten bytes at most). One value has one spelling; a
 * non-minimal encoding, a tenth byte with a bit above the 64th value bit,
 * or more than ten bytes is malformed.
 */
public final class Leb128 {
    private Leb128() {}

    /** decode reads one canonical unsigned LEB128 at pos (advanced in place),
     * refusing overflow and non-minimal encodings. */
    public static long decode(byte[] data, int[] pos) {
        long result = 0;
        for (int i = 0; i < 10; i++) {
            if (pos[0] >= data.length) {
                throw new Refused("leb128 truncated");
            }
            int b = data[pos[0]++] & 0xFF;
            if (i == 9) {
                if ((b & 0xFE) != 0) {
                    throw new Refused("leb128 overflow");
                }
                if (b == 0) {
                    throw new Refused("leb128 non-minimal");
                }
                result |= 1L << 63;
                return result;
            }
            result |= (long) (b & 0x7F) << (i * 7);
            if ((b & 0x80) == 0) {
                if (i > 0 && (b & 0x7F) == 0) {
                    throw new Refused("leb128 non-minimal");
                }
                return result;
            }
        }
        throw new Refused("leb128 overflow");
    }

    /** encode writes value as its one canonical unsigned LEB128 spelling. */
    public static byte[] encode(long value) {
        if (value < 0) {
            throw new InvalidValue("leb128 encodes unsigned values only");
        }
        byte[] buf = new byte[10];
        int n = 0;
        do {
            int b = (int) (value & 0x7F);
            value >>>= 7;
            if (value != 0) {
                b |= 0x80;
            }
            buf[n++] = (byte) b;
        } while (value != 0);
        byte[] out = new byte[n];
        System.arraycopy(buf, 0, out, 0, n);
        return out;
    }
}
`

const utf8Src = `package schema;

/**
 * Strict UTF-8 well-formedness (Unicode Table 3-7; docs/PACKET-WIRE-ALGORITHM.md
 * §3.6): overlong forms, encoded surrogates, code points above U+10FFFF,
 * truncated sequences, bare continuations and the bytes 0xFE/0xFF all refuse.
 */
public final class Utf8 {
    private Utf8() {}

    public static void check(byte[] b) {
        check(b, 0, b.length);
    }

    public static void check(byte[] b, int off, int len) {
        int i = off;
        int end = off + len;
        while (i < end) {
            int c = b[i++] & 0xFF;
            if (c < 0x80) {
                continue;
            }
            if (c < 0xC2) {
                throw new Refused("ill-formed UTF-8");
            }
            if (c < 0xE0) {
                if (i + 1 > end || (b[i] & 0xC0) != 0x80) {
                    throw new Refused("ill-formed UTF-8");
                }
                i += 1;
            } else if (c < 0xF0) {
                if (i + 2 > end) {
                    throw new Refused("ill-formed UTF-8");
                }
                int c1 = b[i] & 0xFF;
                int c2 = b[i + 1] & 0xFF;
                if ((c1 & 0xC0) != 0x80 || (c2 & 0xC0) != 0x80) {
                    throw new Refused("ill-formed UTF-8");
                }
                if (c == 0xE0 && c1 < 0xA0) {
                    throw new Refused("ill-formed UTF-8");
                }
                if (c == 0xED && c1 >= 0xA0) {
                    throw new Refused("ill-formed UTF-8");
                }
                i += 2;
            } else if (c < 0xF5) {
                if (i + 3 > end) {
                    throw new Refused("ill-formed UTF-8");
                }
                int c1 = b[i] & 0xFF;
                int c2 = b[i + 1] & 0xFF;
                int c3 = b[i + 2] & 0xFF;
                if ((c1 & 0xC0) != 0x80 || (c2 & 0xC0) != 0x80 || (c3 & 0xC0) != 0x80) {
                    throw new Refused("ill-formed UTF-8");
                }
                if (c == 0xF0 && c1 < 0x90) {
                    throw new Refused("ill-formed UTF-8");
                }
                if (c == 0xF4 && c1 >= 0x90) {
                    throw new Refused("ill-formed UTF-8");
                }
                i += 3;
            } else {
                throw new Refused("ill-formed UTF-8");
            }
        }
    }
}
`

const fnvSrc = `package schema;

import java.nio.charset.StandardCharsets;

/** fnv1a64: the one 64-bit identity hash a table-wire id derives from
 * (docs/SPEC-TABLES.md §5). */
public final class Fnv {
    private Fnv() {}

    public static long hash(String name) {
        return hash(name.getBytes(StandardCharsets.UTF_8));
    }

    public static long hash(byte[] bytes) {
        long h = 0xcbf29ce484222325L;
        for (byte b : bytes) {
            h ^= (b & 0xFF);
            h *= 0x100000001b3L;
        }
        return h;
    }
}
`

const idTableSrc = `package schema;

/**
 * The variable form's id table (docs/SPEC-TABLES.md §3): every id the body
 * used, once each, in first-use order, resolved once at open. An entry is
 * fnv1a64(name); reference k names the k-th entry, counted from 1, and 0
 * names no id. The table is the file's trailer: the final eight bytes are the
 * entry count (u64 LE), preceded by 8*count entry words.
 */
public final class IdTable {
    private final long[] entries;

    public IdTable(long[] entries) {
        this.entries = entries;
    }

    public int count() {
        return entries.length;
    }

    /** idAt resolves reference k (1-based) to its id. */
    public long idAt(int ref) {
        if (ref < 1 || ref > entries.length) {
            throw new Refused("reference above the entry count: " + ref);
        }
        return entries[ref - 1];
    }

    /** read parses the trailing id table from the end of a variable-form
     * file. The entry count is bounded by 4096 (§3), judged on the eight-byte
     * count alone before any id is read. */
    public static IdTable read(byte[] wire) {
        int n = wire.length;
        if (n < 9) {
            throw new Refused("file too short to read the id table");
        }
        long count = readLE64(wire, n - 8);
        if (count < 0 || count > 4096) {
            throw new Refused("id table entry count out of bound");
        }
        int bytes = (int) count * 8;
        int start = n - 8 - bytes;
        if (start < 1) {
            throw new Refused("id table runs past the front of the file");
        }
        long[] entries = new long[(int) count];
        for (int i = 0; i < count; i++) {
            entries[i] = readLE64(wire, start + i * 8);
        }
        return new IdTable(entries);
    }

    private static long readLE64(byte[] b, int off) {
        long v = 0;
        for (int i = 0; i < 8; i++) {
            v |= (long) (b[off + i] & 0xFF) << (i << 3);
        }
        return v;
    }
}
`

const loadReportSrc = `package schema;

/** The table-wire load report (docs/SPEC-TABLES.md §4): what a load counted.
 * A refused load moves no counter. */
public final class LoadReport {
    private long unknown;

    public void countUnknown() {
        unknown++;
    }

    public long unknown() {
        return unknown;
    }

    public boolean ok() {
        return true;
    }
}
`
