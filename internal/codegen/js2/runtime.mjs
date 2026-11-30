// schema js2 runtime — the packet wire and the form-1 / form-3 table frame
// core, implemented clean-room from docs/SPEC.md, docs/PACKET-WIRE-ALGORITHM.md
// and docs/SPEC-TABLES.md §3. Plain ES2024, zero TypeScript, no dependencies.
//
// The packet stream is a bit cursor over a byte buffer, LSB-first, 64-bit
// little-endian scratch words (PACKET-WIRE-ALGORITHM.md §1). The table wire is
// a little-endian byte stream whose lengths, counts and references are
// canonical unsigned LEB128 (SPEC-TABLES.md §3).

// Refused is a terminal read refusal (SPEC §5): decode nothing further, the
// output object is unspecified. reason names the refusal.
export class Refused extends Error {
  constructor(reason) {
    super("refused: " + reason);
    this.name = "Refused";
    this.reason = reason;
  }
}

// InvalidValue is a write-side value error: the caller's value is outside the
// writer's contract (SPEC §5.1). JavaScript refuses in every build.
export class InvalidValue extends Error {
  constructor(reason) {
    super("invalid value: " + reason);
    this.name = "InvalidValue";
    this.reason = reason;
  }
}

// ---- the packet stream (PACKET-WIRE-ALGORITHM.md §1) ----

// BitWriter packs bits LSB-first into a multiple-of-8 byte buffer, staging
// bits low-to-high in a 64-bit scratch word that is stored little-endian when
// it fills.
export class BitWriter {
  constructor() {
    this.bytes = [];
    this.scratch = 0n;
    this.scratchBits = 0;
    this.bitsWritten = 0;
  }

  // putBits writes n bits (1..32) of value, least-significant bit first in
  // the stream. value must fit in n bits.
  putBits(value, n) {
    if (n < 1 || n > 32) throw new InvalidValue("putBits width " + n);
    const v = BigInt(value);
    const mask = (1n << BigInt(n)) - 1n;
    if (v < 0n || v > mask) throw new InvalidValue("putBits value does not fit " + n + " bits");
    this.scratch |= v << BigInt(this.scratchBits);
    const next = this.scratchBits + n;
    if (next >= 64) {
      this.#storeQword(this.scratch);
      this.scratch = v >> BigInt(64 - this.scratchBits);
      this.scratchBits = next - 64;
    } else {
      this.scratchBits = next;
    }
    this.bitsWritten += n;
  }

  // putValue writes n bits (1..64) of value, low 32-bit group first (§1.4).
  putValue(value, n) {
    if (n < 1 || n > 64) throw new InvalidValue("putValue width " + n);
    const v = BigInt(value);
    if (n <= 32) {
      this.putBits(v, n);
      return;
    }
    this.putBits(v & 0xffffffffn, 32);
    this.putBits(v >> 32n, n - 32);
  }

  // align pads with zero bits to the next byte boundary.
  align() {
    const rem = this.bitsWritten % 8;
    if (rem !== 0) this.putBits(0, 8 - rem);
  }

  // flush stores a trailing partial scratch word, if any.
  flush() {
    if (this.scratchBits !== 0) {
      this.#storeQword(this.scratch);
      this.scratch = 0n;
      this.scratchBits = 0;
    }
  }

  // finish flushes and returns the packet: CEIL8(bitsWritten) bytes, the
  // trailing partial qword truncated (§1, BYTES_WRITTEN).
  finish() {
    this.flush();
    const n = Math.ceil(this.bitsWritten / 8);
    return new Uint8Array(this.bytes.slice(0, n));
  }

  #storeQword(v) {
    for (let i = 0; i < 8; i++) {
      this.bytes.push(Number((v >> BigInt(8 * i)) & 0xffn));
    }
  }
}

// BitReader reads bits LSB-first from a byte buffer. numBytes is the packet's
// length; the allocation may extend past it, and those slack bytes are loaded
// but never interpreted (§1).
export class BitReader {
  constructor(data, numBytes) {
    this.data = data;
    this.numBytes = numBytes;
    this.bitsRead = 0;
  }

  // getBits reads n bits (1..32) as an unsigned number.
  getBits(n) {
    if (n < 1 || n > 32) throw new Refused("bit width out of range");
    if (this.bitsRead + n > 8 * this.numBytes) throw new Refused("exhaustion");
    const window = this.#window();
    const out = Number((window >> BigInt(this.bitsRead & 7)) & ((1n << BigInt(n)) - 1n));
    this.bitsRead += n;
    return out;
  }

  // getValue reads n bits (1..64), low 32-bit group first, as a BigInt.
  getValue(n) {
    if (n < 1 || n > 64) throw new Refused("bit width out of range");
    if (n <= 32) return BigInt(this.getBits(n));
    const lo = BigInt(this.getBits(32));
    const hi = BigInt(this.getBits(n - 32));
    return (hi << 32n) | lo;
  }

  // align skips to the next byte boundary, refusing nonzero padding.
  align() {
    const rem = this.bitsRead % 8;
    if (rem !== 0) {
      const v = this.getBits(8 - rem);
      if (v !== 0) throw new Refused("nonzero padding");
    }
  }

  // end runs once, after the top-level object (§3): it refuses a whole byte
  // left over, or nonzero unused bits in the final byte.
  end() {
    const remaining = 8 * this.numBytes - this.bitsRead;
    if (remaining >= 8) throw new Refused("trailing bytes");
    if (remaining === 0) return;
    if (this.getBits(remaining) !== 0) throw new Refused("nonzero tail padding");
  }

  #window() {
    const byte = this.bitsRead >> 3;
    let v = 0n;
    for (let i = 0; i < 8; i++) {
      const idx = byte + i;
      const b = idx < this.data.length ? BigInt(this.data[idx]) : 0n;
      v |= b << BigInt(8 * i);
    }
    return v;
  }
}

// ---- canonical unsigned LEB128 (SPEC-TABLES.md §3) ----

const LEB128_MAX_BYTES = 10;

// encodeUleb encodes value as a canonical unsigned LEB128 byte array. Value
// must fit 64 bits.
export function encodeUleb(value) {
  let v = BigInt(value);
  if (v < 0n) throw new InvalidValue("negative leb128");
  if (v >= (1n << 64n)) throw new InvalidValue("leb128 overflow");
  const out = [];
  do {
    let b = Number(v & 0x7fn);
    v >>= 7n;
    if (v !== 0n) b |= 0x80;
    out.push(b);
  } while (v !== 0n);
  return out;
}

// decodeUlebAt decodes a canonical unsigned LEB128 at bytes[pos], returning
// { value, next }. It refuses overflow (past 64 bits), a non-minimal encoding
// and a truncated one.
export function decodeUlebAt(bytes, pos) {
  let result = 0n;
  let count = 0;
  for (let shift = 0n; ; shift += 7n) {
    if (pos >= bytes.length) throw new Refused("leb128 truncated");
    const b = bytes[pos];
    pos += 1;
    count += 1;
    if (count > LEB128_MAX_BYTES) throw new Refused("leb128 overflow");
    const group = b & 0x7f;
    if (count === LEB128_MAX_BYTES && group > 1) throw new Refused("leb128 overflow");
    result |= BigInt(group) << shift;
    if ((b & 0x80) === 0) {
      if (count > 1 && group === 0) throw new Refused("leb128 non-minimal");
      return { value: result, next: pos };
    }
    if (count === LEB128_MAX_BYTES) throw new Refused("leb128 overflow");
  }
}

// ---- little-endian u64 / u32 helpers ----

export function readU64LE(bytes, pos) {
  let v = 0n;
  for (let i = 0; i < 8; i++) {
    v |= BigInt(bytes[pos + i]) << BigInt(8 * i);
  }
  return v;
}

export function readU32LE(bytes, pos) {
  return (bytes[pos] | (bytes[pos + 1] << 8) | (bytes[pos + 2] << 16) | (bytes[pos + 3] << 24)) >>> 0;
}

export function pushU64LE(arr, value) {
  const v = BigInt(value) & 0xffffffffffffffffn;
  for (let i = 0; i < 8; i++) {
    arr.push(Number((v >> BigInt(8 * i)) & 0xffn));
  }
}

// ---- text content (SPEC.md §4.7, §4.12; PACKET-WIRE-ALGORITHM.md §3.6) ----

// wellFormedUtf8 reports whether bytes[start .. start+len) is well-formed UTF-8
// under Unicode Table 3-7: no overlong form, no surrogate (U+D800..U+DFFF),
// no code point above U+10FFFF, no truncated sequence, no bare continuation,
// and never 0xFE / 0xFF.
export function wellFormedUtf8(bytes, start, len) {
  const end = start + len;
  let i = start;
  while (i < end) {
    const b0 = bytes[i];
    if (b0 < 0x80) {
      i += 1;
      continue;
    }
    let cp;
    let need;
    if (b0 >= 0xc2 && b0 <= 0xdf) {
      cp = b0 & 0x1f;
      need = 1;
    } else if (b0 >= 0xe0 && b0 <= 0xef) {
      cp = b0 & 0x0f;
      need = 2;
    } else if (b0 >= 0xf0 && b0 <= 0xf4) {
      cp = b0 & 0x07;
      need = 3;
    } else {
      return false; // 0x80..0xc1 overlong lead, or 0xf5..0xff / 0xfe / 0xff
    }
    if (i + need >= end) return false;
    for (let k = 1; k <= need; k++) {
      const b = bytes[i + k];
      if ((b & 0xc0) !== 0x80) return false;
      cp = (cp << 6) | (b & 0x3f);
    }
    if (need === 2 && cp < 0x800) return false; // 0xe0 0x80..0x9f overlong
    if (need === 3 && cp < 0x10000) return false; // 0xf0 0x80..0x8f overlong
    if (cp > 0x10ffff) return false;
    if (cp >= 0xd800 && cp <= 0xdfff) return false; // surrogate
    i += need + 1;
  }
  return true;
}

// hasZeroByte reports whether bytes[start .. start+len) holds a 0x00 byte.
export function hasZeroByte(bytes, start, len) {
  for (let i = start; i < start + len; i++) {
    if (bytes[i] === 0) return true;
  }
  return false;
}

// ---- finite floats (SPEC.md §4.3) ----

// isFiniteF32 reports whether the raw IEEE-754 32-bit pattern is finite.
export function isFiniteF32(bits) {
  const exp = (bits >>> 23) & 0xff;
  return exp !== 0xff;
}

// isFiniteF64 reports whether the raw IEEE-754 64-bit pattern is finite.
export function isFiniteF64(bits) {
  const exp = Number((bits >> 52n) & 0x7ffn);
  return exp !== 0x7ff;
}

// ---- fnv1a64 name hashing (SPEC-TABLES.md §5) ----

const FNV_OFFSET = 0xcbf29ce484222325n;
const FNV_PRIME = 0x100000001b3n;

// fnv1a64Bytes hashes the bytes of a name with fnv1a64.
export function fnv1a64Bytes(bytes) {
  let h = FNV_OFFSET;
  for (const b of bytes) {
    h ^= BigInt(b);
    h = (h * FNV_PRIME) & 0xffffffffffffffffn;
  }
  return h;
}

// fnv1a64 hashes the UTF-8 bytes of a wire name (SPEC-TABLES.md §5).
export function fnv1a64(name) {
  return fnv1a64Bytes(new TextEncoder().encode(name));
}

// ---- the id table and the load report (SPEC-TABLES.md §3, §4) ----

const ID_TABLE_MAX = 4096;

// IdTable is the variable form's trailer: the entries in first-use order, each
// a fixed little-endian u64, followed by the eight-byte entry count.
export class IdTable {
  constructor(ids) {
    this.ids = ids;
  }

  static fromBytes(bytes) {
    if (bytes.length < 8) throw new Refused("wire_damaged");
    const count = readU64LE(bytes, bytes.length - 8);
    if (count > BigInt(ID_TABLE_MAX)) throw new Refused("wire_damaged");
    const n = Number(count);
    const start = bytes.length - 8 - 8 * n;
    if (start < 0) throw new Refused("wire_damaged");
    const ids = [];
    const seen = new Set();
    for (let i = 0; i < n; i++) {
      const id = readU64LE(bytes, start + 8 * i);
      if (seen.has(id)) throw new Refused("wire_damaged");
      seen.add(id);
      ids.push(id);
    }
    return new IdTable(ids);
  }

  // resolve turns a reference k (>= 1) into the kth entry's id, and 0 into
  // null. A reference above the entry count is framing damage.
  resolve(ref) {
    if (ref === 0n) return null;
    if (ref > BigInt(this.ids.length)) throw new Refused("wire_damaged");
    return this.ids[Number(ref - 1n)];
  }
}

// LoadReport carries what a load did (SPEC-TABLES.md §6.5): the one refusal
// reason, and the read counters.
export class LoadReport {
  constructor() {
    this.reset();
  }

  reset() {
    this.refused = false;
    this.reason = "";
    this.unknown = 0;
    this.widened = 0;
    this.retained = 0;
    this.retainLost = 0;
  }
}

// readTableFrame validates a form-1 file's frame: the form byte, then the
// trailing id table, and returns { idTable, bodyEnd } where bodyEnd is the
// index just past the root body (the start of the id table).
export function readTableFrame(bytes) {
  if (bytes.length === 0) throw new Refused("truncated");
  if (bytes[0] !== 1) throw new Refused("form");
  if (bytes.length < 9) throw new Refused("truncated");
  const idTable = IdTable.fromBytes(bytes);
  const bodyEnd = bytes.length - 8 - 8 * idTable.ids.length;
  return { idTable, bodyEnd };
}

// ---- the fixed form (form 3) frame (FIXED-FORM-ALGORITHM.md §2) ----

// readForm3Header validates a form-3 file's header and returns the layout hash
// and the layout's byte length. It refuses by direction and by name, in the
// fixed reader's order: the form byte first, then the reserved bytes, then the
// layout length against the file.
export function readForm3Header(bytes) {
  if (bytes.length === 0) throw new Refused("truncated");
  if (bytes[0] !== 3) {
    if (bytes[0] === 1) throw new Refused("previous_form");
    if (bytes[0] === 2) throw new Refused("message_form_as_file");
    throw new Refused("newer_form");
  }
  if (bytes.length < 20) throw new Refused("truncated");
  for (let i = 1; i < 8; i++) {
    if (bytes[i] !== 0) throw new Refused("reserved_not_zero");
  }
  const hash = readU64LE(bytes, 8);
  const layoutLength = readU32LE(bytes, 16);
  if (20 + layoutLength > bytes.length) throw new Refused("layout_malformed");
  return { hash, layoutLength };
}
