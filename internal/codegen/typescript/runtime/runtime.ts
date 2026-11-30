// The schema runtime of one generated TypeScript unit (docs/PORT-RUBY.md,
// ERRORS; docs/PACKET-WIRE-ALGORITHM.md §1). The compiler emits this file as
// runtime/runtime.ts beside the generated modules, so every generated module
// imports one runtime and two units never share or shadow each other's.
//
// The packet wire is LSB-first and bit-packed; the table wire (form 1) is
// byte-oriented with canonical unsigned LEB128 references, counts and lengths.
// Both refusal paths throw: a read throws SchemaRefused and a write throws
// SchemaInvalidValue, matching the Python and Ruby tiers' raise-on-refusal
// shape rather than a bool or null return.

const MASK64 = 0xffffffffffffffffn;
const MASK32 = 0xffffffffn;

// SchemaRefused is a read refusal: the input does not decode. No value comes
// with it, and the caller's objects are untouched. reason is the refusal's
// name, a diagnostic that is never compared across languages.
export class SchemaRefused extends Error {
  readonly reason: string;
  constructor(reason: string, detail?: string) {
    super(detail === undefined ? reason : `${reason}: ${detail}`);
    this.name = "SchemaRefused";
    this.reason = reason;
  }
}

// SchemaInvalidValue is a write refusal: a value outside its contract, raised
// before a byte is written. path names the field and rule the broken rule.
export class SchemaInvalidValue extends Error {
  readonly path: string;
  readonly rule: string;
  constructor(path: string, rule: string) {
    super(`${path}: ${rule}`);
    this.name = "SchemaInvalidValue";
    this.path = path;
    this.rule = rule;
  }
}

// LoadReport is the optional table load report, written on success only. The
// foundation tier counts nothing yet, but the shape is the whole surface's.
export class LoadReport {
  unknown = 0;
  widened = 0;
  retained = 0;
  retainLost = 0;
  refused = false;
  reason = "";

  reset(): void {
    this.unknown = 0;
    this.widened = 0;
    this.retained = 0;
    this.retainLost = 0;
    this.refused = false;
    this.reason = "";
  }
}

// ---------------------------------------------------------------------------
// The packet write stream (docs/PACKET-WIRE-ALGORITHM.md §1): a bit cursor
// over a byte buffer, scratch bits packed low to high, stored little-endian
// qword at a time. The write buffer is a multiple of 8 bytes, at least the
// type's MaxBytes.

export class BitWriter {
  private readonly data: Uint8Array;
  private scratch = 0n;
  private scratchBits = 0;
  private bitsWritten = 0;
  private wordIndex = 0;

  constructor(data: Uint8Array) {
    this.data = data;
  }

  // putBits writes value in [0, 2^n - 1] as n bits, n in [1, 32].
  putBits(value: number, n: number): void {
    const merged = (this.scratch | (BigInt(value) << BigInt(this.scratchBits))) & MASK64;
    const next = this.scratchBits + n;
    if (next >= 64) {
      this.storeQword(merged);
      this.scratch = BigInt(value) >> BigInt(64 - this.scratchBits);
      this.scratchBits = next - 64;
    } else {
      this.scratch = merged;
      this.scratchBits = next;
    }
    this.bitsWritten += n;
  }

  // putBig writes value in [0, 2^n - 1] as n bits, n in [33, 64]: the low 32
  // bits first, then the high remainder (docs/PACKET-WIRE-ALGORITHM.md §1.4).
  putBig(value: bigint, n: number): void {
    this.putBits(Number(value & MASK32), 32);
    this.putBits(Number(value >> 32n), n - 32);
  }

  // align zero-pads to the next byte boundary; nothing is written when the
  // cursor is already byte-aligned.
  align(): void {
    const rem = this.bitsWritten % 8;
    if (rem !== 0) {
      this.putBits(0, 8 - rem);
    }
  }

  // flush stores the trailing partial qword. Always call after the last field
  // before reading bytesWritten.
  flush(): void {
    if (this.scratchBits !== 0) {
      this.storeQword(this.scratch);
      this.scratch = 0n;
      this.scratchBits = 0;
    }
  }

  // bytesWritten is the packet size after flush: CEIL8(bitsWritten).
  bytesWritten(): number {
    return Math.ceil(this.bitsWritten / 8);
  }

  private storeQword(v: bigint): void {
    v &= MASK64;
    const base = this.wordIndex * 8;
    for (let i = 0; i < 8; i++) {
      this.data[base + i] = Number(v & 0xffn);
      v >>= 8n;
    }
    this.wordIndex++;
  }
}

// ---------------------------------------------------------------------------
// The packet read stream (docs/PACKET-WIRE-ALGORITHM.md §1): the allocation
// extends at least 8 bytes past numBytes, so the unconditional 64-bit window
// load never reads past the buffer. A refusal poisons the cursor: every later
// read throws too.

export class BitReader {
  private readonly data: Uint8Array;
  private readonly numBytes: number;
  bitsRead = 0;

  constructor(data: Uint8Array, numBytes: number) {
    this.data = data;
    this.numBytes = numBytes;
  }

  // getBits reads n bits, n in [1, 32], as a u32.
  getBits(n: number): number {
    if (this.bitsRead + n > 8 * this.numBytes) {
      throw new SchemaRefused("past_end");
    }
    const byteOff = this.bitsRead >> 3;
    const bitOff = this.bitsRead & 7;
    const window = this.loadQword(byteOff);
    const out = Number((window >> BigInt(bitOff)) & ((1n << BigInt(n)) - 1n));
    this.bitsRead += n;
    return out;
  }

  // getBig reads n bits, n in [33, 64], low 32 first.
  getBig(n: number): bigint {
    const lo = this.getBits(32);
    const hi = this.getBits(n - 32);
    return (BigInt(hi) << 32n) | BigInt(lo);
  }

  // align refuses nonzero padding between fields (docs/PACKET-WIRE-ALGORITHM.md
  // §1.2).
  align(): void {
    const rem = this.bitsRead % 8;
    if (rem !== 0) {
      const v = this.getBits(8 - rem);
      if (v !== 0) {
        throw new SchemaRefused("nonzero_padding");
      }
    }
  }

  // end runs once, after the top-level object: refuses a whole byte left over
  // (trailing_byte) and nonzero unused bits in the final byte (nonzero_padding).
  // The reported bit count excludes the final byte's unused bits, so the check
  // reads them without advancing bitsRead.
  end(): void {
    const remaining = 8 * this.numBytes - this.bitsRead;
    if (remaining >= 8) {
      throw new SchemaRefused("trailing_byte");
    }
    if (remaining === 0) {
      return;
    }
    const saved = this.bitsRead;
    const trailing = this.getBits(remaining);
    this.bitsRead = saved;
    if (trailing !== 0) {
      throw new SchemaRefused("nonzero_padding");
    }
  }

  private loadQword(byteOff: number): bigint {
    let v = 0n;
    for (let i = 7; i >= 0; i--) {
      const b = this.data[byteOff + i];
      v = (v << 8n) | BigInt(b === undefined ? 0 : b);
    }
    return v;
  }
}

// ---------------------------------------------------------------------------
// Finite float checks: the IEEE-754 bit pattern of a finite value, and the
// read-side refusal of a NaN or an infinity. -0 and subnormals are bit exact.
// The foundation packet surface carries no float field yet; these are the
// runtime's own, ready for the slot that will.

export function float32Bits(value: number): number {
  if (!Number.isFinite(value)) {
    throw new SchemaInvalidValue("float32", "not finite");
  }
  const buf = new ArrayBuffer(4);
  const dv = new DataView(buf);
  dv.setFloat32(0, value, true);
  return dv.getUint32(0, true);
}

export function float64Bits(value: number): bigint {
  if (!Number.isFinite(value)) {
    throw new SchemaInvalidValue("float64", "not finite");
  }
  const buf = new ArrayBuffer(8);
  const dv = new DataView(buf);
  dv.setFloat64(0, value, true);
  return dv.getBigUint64(0, true);
}

export function readFloat32(bits: number): number {
  const buf = new ArrayBuffer(4);
  const dv = new DataView(buf);
  dv.setUint32(0, bits >>> 0, true);
  const value = dv.getFloat32(0, true);
  if (!Number.isFinite(value)) {
    throw new SchemaRefused("non_finite_float");
  }
  return value;
}

export function readFloat64(bits: bigint): number {
  const buf = new ArrayBuffer(8);
  const dv = new DataView(buf);
  dv.setBigUint64(0, bits, true);
  const value = dv.getFloat64(0, true);
  if (!Number.isFinite(value)) {
    throw new SchemaRefused("non_finite_float");
  }
  return value;
}

// ---------------------------------------------------------------------------
// Strict UTF-8 over the used bytes (docs/PACKET-WIRE-ALGORITHM.md §3.6): no
// overlong form, no surrogate code point (a lone surrogate in UTF-16 and its
// UTF-8 encoding both refuse), no code point past 10FFFF, no truncated
// sequence, no bare continuation, no 0xFE / 0xFF.

export function validateUtf8(bytes: Uint8Array): void {
  let i = 0;
  const n = bytes.length;
  while (i < n) {
    const b = bytes[i];
    if (b < 0x80) {
      i++;
      continue;
    }
    let len: number;
    let cp: number;
    let min: number;
    if (b >= 0xc2 && b <= 0xdf) {
      len = 2;
      cp = b & 0x1f;
      min = 0x80;
    } else if (b >= 0xe0 && b <= 0xef) {
      len = 3;
      cp = b & 0x0f;
      min = 0x800;
    } else if (b >= 0xf0 && b <= 0xf4) {
      len = 4;
      cp = b & 0x07;
      min = 0x10000;
    } else {
      throw new SchemaRefused("malformed_utf8");
    }
    if (i + len > n) {
      throw new SchemaRefused("malformed_utf8");
    }
    for (let j = 1; j < len; j++) {
      const c = bytes[i + j];
      if ((c & 0xc0) !== 0x80) {
        throw new SchemaRefused("malformed_utf8");
      }
      cp = (cp << 6) | (c & 0x3f);
    }
    if (cp < min) {
      throw new SchemaRefused("malformed_utf8");
    }
    if (cp >= 0xd800 && cp <= 0xdfff) {
      throw new SchemaRefused("lone_surrogate");
    }
    if (cp > 0x10ffff) {
      throw new SchemaRefused("malformed_utf8");
    }
    i += len;
  }
}

// ---------------------------------------------------------------------------
// Canonical unsigned LEB128 (docs/SPEC-TABLES.md §3): seven value bits a byte,
// the lowest group first, the high bit set on every byte but the last, 64 bits
// of capability. A non-minimal encoding, a value past the 64th bit, or a
// truncated sequence refuses by name.

export function uleb128Bytes(value: bigint): number[] {
  if (value < 0n) {
    throw new SchemaInvalidValue("leb128", "negative");
  }
  const out: number[] = [];
  let v = value;
  do {
    let b = Number(v & 0x7fn);
    v >>= 7n;
    if (v !== 0n) {
      b |= 0x80;
    }
    out.push(b);
  } while (v !== 0n);
  return out;
}

export function readUleb128(data: Uint8Array, cursor: { index: number }): bigint {
  let value = 0n;
  let shift = 0n;
  for (let i = 0; i < 10; i++) {
    if (cursor.index >= data.length) {
      throw new SchemaRefused("truncated_leb128");
    }
    const b = data[cursor.index++];
    if (i === 9 && (b & 0xfe) !== 0) {
      throw new SchemaRefused("leb128_overflow");
    }
    value |= BigInt(b & 0x7f) << shift;
    if ((b & 0x80) === 0) {
      if (i > 0 && (b & 0x7f) === 0) {
        throw new SchemaRefused("non_canonical_leb128");
      }
      return value;
    }
    shift += 7n;
  }
  throw new SchemaRefused("leb128_overflow");
}

// ---------------------------------------------------------------------------
// The table wire (docs/SPEC-TABLES.md §3): little-endian, byte-oriented. These
// are the frame pieces the generated table shell uses.

export const FORM_VARIABLE = 1;
export const FORM_MESSAGE = 2;
export const FORM_FIXED = 3;

// The field kinds a foundation table slot carries (docs/SPEC-TABLES.md §3).
export const KIND_BOOL = 1;
export const KIND_I8 = 2;
export const KIND_I16 = 3;
export const KIND_I32 = 4;
export const KIND_I64 = 5;
export const KIND_U8 = 6;
export const KIND_U16 = 7;
export const KIND_U32 = 8;
export const KIND_U64 = 9;

export function pushU64LE(out: number[], value: bigint): void {
  let v = value;
  for (let i = 0; i < 8; i++) {
    out.push(Number(v & 0xffn));
    v >>= 8n;
  }
}

export function readU64LE(data: Uint8Array, cursor: { index: number }): bigint {
  let v = 0n;
  for (let i = 0; i < 8; i++) {
    if (cursor.index >= data.length) {
      throw new SchemaRefused("truncated_u64");
    }
    v |= BigInt(data[cursor.index++]) << BigInt(8 * i);
  }
  return v;
}

// fnv1a64 is the id a field's name, an enum variant's name, a union arm's name
// or a table's name hashes to on the id-table wire (docs/SPEC-TABLES.md §5).
// Schema identifiers are ASCII, so each code unit is one byte.
export function fnv1a64(name: string): bigint {
  let h = 0xcbf29ce484222325n;
  for (let i = 0; i < name.length; i++) {
    h ^= BigInt(name.charCodeAt(i));
    h = (h * 0x100000001b3n) & MASK64;
  }
  return h;
}
