// Package rust2 emits the rust2 target (see rust2.go). This file holds the
// clean-room runtime, written as a Rust 2021 source the emitter and the
// foundation oracle both compile directly with rustc — no Cargo, no registry
// (docs/PACKET-WIRE-ALGORITHM.md, docs/SPEC-TABLES.md §3,
// docs/FIXED-FORM-ALGORITHM.md §1–§4).
package rust2

// runtimeSource is the whole runtime: the LSB-first packet BitWriter/BitReader
// and the form-1 / form-3 table frame core (canonical unsigned LEB128, the id
// table, the load report, and the Refused / InvalidValue error classes).
const runtimeSource = `#![allow(dead_code)]

// The clean-room rust2 runtime: the LSB-first packet bit stream
// (docs/PACKET-WIRE-ALGORITHM.md) and the form-1 / form-3 table frame core
// (docs/SPEC-TABLES.md §3, docs/FIXED-FORM-ALGORITHM.md §1–§4).

/// A read-side wire refusal. REFUSE is total: nothing after it is decoded
/// (SPEC.md §5, docs/PACKET-WIRE-ALGORITHM.md §0).
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Refusal {
    /// The stream ended in the middle of a field.
    Exhausted,
    /// Nonzero alignment padding.
    NonZeroPadding,
    /// A whole byte remains after the top-level object.
    TrailingBytes,
    /// The final byte's unused bits are nonzero.
    NonZeroTailPadding,
    /// A const(V, N) item read a value that is not V.
    ConstMismatch,
    /// A reserved(N) item read a nonzero value.
    ReservedNonZero,
    /// A float field read a NaN or an infinity.
    NonFiniteFloat,
    /// A string carried an interior zero byte.
    InteriorNull,
    /// A string carried bytes that are not well-formed UTF-8.
    BadUtf8,
    /// A non-minimal LEB128 encoding.
    LebNonMinimal,
    /// A LEB128 encoding past 64 bits.
    LebOverflow,
    /// The form byte names a form this reader does not carry.
    UnknownForm,
    /// The table wire is malformed.
    WireDamaged,
}

/// A write-side contract breach: a value the writer refuses in every build
/// (SPEC.md §5.1).
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum InvalidValue {
    ValueOutOfRange,
    NonFiniteFloat,
    InteriorNull,
    BadUtf8,
    TooManyIds,
}

pub type RResult<T> = Result<T, Refusal>;
pub type WResult<T> = Result<T, InvalidValue>;

/// The packet bit stream writer: LSB-first, 64-bit little-endian words.
pub struct BitWriter {
    data: Vec<u8>,
    scratch: u64,
    scratch_bits: u32,
    bits_written: u64,
    word_index: usize,
}

impl BitWriter {
    /// A write buffer sized to hold at least the given bytes, rounded up to the
    /// 8-byte qword granularity (docs/PACKET-WIRE-ALGORITHM.md §1).
    pub fn with_capacity(bytes: usize) -> BitWriter {
        let mut len = if bytes == 0 { 8 } else { bytes };
        let rem = len % 8;
        if rem != 0 {
            len += 8 - rem;
        }
        BitWriter {
            data: vec![0u8; len],
            scratch: 0,
            scratch_bits: 0,
            bits_written: 0,
            word_index: 0,
        }
    }

    fn store_word(&mut self, word: u64) {
        let off = self.word_index * 8;
        self.data[off..off + 8].copy_from_slice(&word.to_le_bytes());
    }

    /// PUT_BITS: n in [1, 32], value in [0, 2^n - 1].
    pub fn put_bits(&mut self, value: u32, n: u32) -> WResult<()> {
        debug_assert!(n >= 1 && n <= 32);
        if n < 32 && (value >> n) != 0 {
            return Err(InvalidValue::ValueOutOfRange);
        }
        let v = value as u64;
        self.scratch |= v << self.scratch_bits;
        let new = self.scratch_bits + n;
        if new >= 64 {
            self.store_word(self.scratch);
            self.word_index += 1;
            self.scratch = v >> (64 - self.scratch_bits);
            self.scratch_bits = new - 64;
        } else {
            self.scratch_bits = new;
        }
        self.bits_written += n as u64;
        Ok(())
    }

    /// PUT_VALUE: n in [1, 64], wider than 32 split low 32 first.
    pub fn put_value(&mut self, value: u64, n: u32) -> WResult<()> {
        if n < 64 && (value >> n) != 0 {
            return Err(InvalidValue::ValueOutOfRange);
        }
        if n <= 32 {
            self.put_bits(value as u32, n)
        } else {
            self.put_bits(value as u32, 32)?;
            self.put_bits((value >> 32) as u32, n - 32)
        }
    }

    /// ALIGN_WRITE: zero-pad to the next byte boundary.
    pub fn align(&mut self) {
        let rem = self.bits_written % 8;
        if rem != 0 {
            let _ = self.put_bits(0, (8 - rem) as u32);
        }
    }

    /// PUT_BYTES after an implicit align.
    pub fn put_bytes(&mut self, bytes: &[u8]) -> WResult<()> {
        self.align();
        self.flush();
        let start = (self.bits_written / 8) as usize;
        self.data[start..start + bytes.len()].copy_from_slice(bytes);
        self.bits_written += (8 * bytes.len()) as u64;
        self.word_index = (self.bits_written / 64) as usize;
        // Reload the trailing partial qword, masked to its tail bits.
        let tail = self.bits_written % 64;
        self.scratch = 0;
        self.scratch_bits = tail as u32;
        if tail != 0 {
            let off = self.word_index * 8;
            self.scratch = u64::from_le_bytes(self.data[off..off + 8].try_into().unwrap());
            self.scratch &= (1u64 << tail).wrapping_sub(1);
        }
        Ok(())
    }

    fn flush(&mut self) {
        if self.scratch_bits != 0 {
            self.store_word(self.scratch);
            self.scratch = 0;
            self.scratch_bits = 0;
            self.word_index += 1;
        }
    }

    /// The logical bit count written so far.
    pub fn bits_written(&self) -> u64 {
        self.bits_written
    }

    /// FLUSH then return the packet bytes (CEIL8(bits_written) bytes).
    pub fn finish(mut self) -> Vec<u8> {
        self.flush();
        let n = ((self.bits_written + 7) / 8) as usize;
        self.data.truncate(n);
        self.data
    }
}

/// The packet bit stream reader: LSB-first, 64-bit little-endian words.
pub struct BitReader<'a> {
    data: &'a [u8],
    num_bytes: usize,
    bits_read: u64,
    failed: bool,
}

impl<'a> BitReader<'a> {
    pub fn new(data: &'a [u8]) -> BitReader<'a> {
        BitReader {
            data,
            num_bytes: data.len(),
            bits_read: 0,
            failed: false,
        }
    }

    fn load_word(&self, byte: usize) -> u64 {
        let mut v = 0u64;
        for i in 0..8 {
            let b = self.data.get(byte + i).copied().unwrap_or(0);
            v |= (b as u64) << (8 * i);
        }
        v
    }

    /// GET_BITS: n in [1, 32].
    pub fn get_bits(&mut self, n: u32) -> RResult<u32> {
        debug_assert!(n >= 1 && n <= 32);
        if self.failed {
            return Err(Refusal::Exhausted);
        }
        if self.bits_read + n as u64 > 8 * self.num_bytes as u64 {
            self.failed = true;
            return Err(Refusal::Exhausted);
        }
        let window = self.load_word((self.bits_read >> 3) as usize);
        let shift = self.bits_read & 7;
        let mask = if n == 32 { u32::MAX } else { (1u32 << n) - 1 };
        let out = ((window >> shift) as u32) & mask;
        self.bits_read += n as u64;
        Ok(out)
    }

    /// GET_VALUE: n in [1, 64], wider than 32 read low 32 first.
    pub fn get_value(&mut self, n: u32) -> RResult<u64> {
        if n <= 32 {
            Ok(self.get_bits(n)? as u64)
        } else {
            let lo = self.get_bits(32)? as u64;
            let hi = self.get_bits(n - 32)? as u64;
            Ok((hi << 32) | lo)
        }
    }

    /// ALIGN_READ: refuse nonzero padding.
    pub fn align(&mut self) -> RResult<()> {
        let rem = self.bits_read % 8;
        if rem != 0 {
            let v = self.get_bits((8 - rem) as u32)?;
            if v != 0 {
                return Err(Refusal::NonZeroPadding);
            }
        }
        Ok(())
    }

    /// GET_BYTES after an implicit align.
    pub fn get_bytes(&mut self, n: usize) -> RResult<Vec<u8>> {
        self.align()?;
        if self.bits_read as usize + 8 * n > 8 * self.num_bytes {
            return Err(Refusal::Exhausted);
        }
        let start = (self.bits_read >> 3) as usize;
        let mut out = vec![0u8; n];
        out.copy_from_slice(&self.data[start..start + n]);
        self.bits_read += (8 * n) as u64;
        Ok(out)
    }

    /// The logical bit count consumed (excludes the final byte's unused bits).
    pub fn bits_read(&self) -> u64 {
        self.bits_read
    }

    /// END: refuse a whole trailing byte or nonzero tail padding. The logical
    /// cursor is not advanced past the final byte's unused bits
    /// (docs/PACKET-WIRE-ALGORITHM.md §3).
    pub fn finish(&mut self) -> RResult<()> {
        if self.failed {
            return Err(Refusal::Exhausted);
        }
        let remaining = 8 * self.num_bytes as u64 - self.bits_read;
        if remaining >= 8 {
            return Err(Refusal::TrailingBytes);
        }
        if remaining == 0 {
            return Ok(());
        }
        let window = self.load_word((self.bits_read >> 3) as usize);
        let shift = self.bits_read & 7;
        let mask = (1u64 << remaining) - 1;
        let v = (window >> shift) & mask;
        if v != 0 {
            return Err(Refusal::NonZeroTailPadding);
        }
        Ok(())
    }
}

/// The IEEE-754 bit pattern of a finite float (SPEC.md §4.3).
pub fn put_f32(w: &mut BitWriter, v: f32) -> WResult<()> {
    if !v.is_finite() {
        return Err(InvalidValue::NonFiniteFloat);
    }
    w.put_bits(v.to_bits(), 32)
}

pub fn put_f64(w: &mut BitWriter, v: f64) -> WResult<()> {
    if !v.is_finite() {
        return Err(InvalidValue::NonFiniteFloat);
    }
    w.put_value(v.to_bits(), 64)
}

pub fn get_f32(r: &mut BitReader) -> RResult<f32> {
    let bits = r.get_bits(32)?;
    let v = f32::from_bits(bits);
    if !v.is_finite() {
        return Err(Refusal::NonFiniteFloat);
    }
    Ok(v)
}

pub fn get_f64(r: &mut BitReader) -> RResult<f64> {
    let bits = r.get_value(64)?;
    let v = f64::from_bits(bits);
    if !v.is_finite() {
        return Err(Refusal::NonFiniteFloat);
    }
    Ok(v)
}

/// Strict UTF-8 under Unicode Table 3-7: overlong forms, encoded surrogates,
/// code points above U+10FFFF, truncated sequences, bare continuations and the
/// bytes 0xFE / 0xFF all refuse (docs/PACKET-WIRE-ALGORITHM.md §3.6).
pub fn check_utf8(b: &[u8]) -> RResult<()> {
    let n = b.len();
    let mut i = 0;
    while i < n {
        let c = b[i];
        if c <= 0x7F {
            i += 1;
        } else if (0xC2..=0xDF).contains(&c) {
            if i + 1 >= n || (b[i + 1] & 0xC0) != 0x80 {
                return Err(Refusal::BadUtf8);
            }
            i += 2;
        } else if c == 0xE0 {
            if i + 2 >= n || !(0xA0..=0xBF).contains(&b[i + 1]) || (b[i + 2] & 0xC0) != 0x80 {
                return Err(Refusal::BadUtf8);
            }
            i += 3;
        } else if (0xE1..=0xEC).contains(&c) || (0xEE..=0xEF).contains(&c) {
            if i + 2 >= n || (b[i + 1] & 0xC0) != 0x80 || (b[i + 2] & 0xC0) != 0x80 {
                return Err(Refusal::BadUtf8);
            }
            i += 3;
        } else if c == 0xED {
            if i + 2 >= n || !(0x80..=0xBF).contains(&b[i + 1]) || (b[i + 2] & 0xC0) != 0x80 {
                return Err(Refusal::BadUtf8);
            }
            // 0xED 0xA0..0xBF encodes a surrogate: refuse.
            if (0xA0..=0xBF).contains(&b[i + 1]) {
                return Err(Refusal::BadUtf8);
            }
            i += 3;
        } else if c == 0xF0 {
            if i + 3 >= n
                || !(0x90..=0xBF).contains(&b[i + 1])
                || (b[i + 2] & 0xC0) != 0x80
                || (b[i + 3] & 0xC0) != 0x80
            {
                return Err(Refusal::BadUtf8);
            }
            i += 4;
        } else if (0xF1..=0xF3).contains(&c) {
            if i + 3 >= n
                || (b[i + 1] & 0xC0) != 0x80
                || (b[i + 2] & 0xC0) != 0x80
                || (b[i + 3] & 0xC0) != 0x80
            {
                return Err(Refusal::BadUtf8);
            }
            i += 4;
        } else if c == 0xF4 {
            if i + 3 >= n
                || !(0x80..=0x8F).contains(&b[i + 1])
                || (b[i + 2] & 0xC0) != 0x80
                || (b[i + 3] & 0xC0) != 0x80
            {
                return Err(Refusal::BadUtf8);
            }
            i += 4;
        } else {
            return Err(Refusal::BadUtf8);
        }
    }
    Ok(())
}

/// A string's content: interior null then well-formed UTF-8.
pub fn check_string(b: &[u8]) -> RResult<()> {
    if b.iter().any(|&c| c == 0) {
        return Err(Refusal::InteriorNull);
    }
    check_utf8(b)
}

/// Canonical unsigned LEB128: seven value bits a byte, the low group first,
/// the high bit set on every byte but the last, 64-bit capability
/// (docs/SPEC-TABLES.md §3).
pub fn write_leb128(out: &mut Vec<u8>, mut v: u64) {
    loop {
        let mut byte = (v & 0x7F) as u8;
        v >>= 7;
        if v != 0 {
            byte |= 0x80;
        }
        out.push(byte);
        if v == 0 {
            break;
        }
    }
}

pub fn read_leb128(bytes: &[u8], pos: &mut usize) -> RResult<u64> {
    let mut result: u64 = 0;
    let mut shift: u32 = 0;
    for i in 0..10 {
        if *pos >= bytes.len() {
            return Err(Refusal::WireDamaged);
        }
        let byte = bytes[*pos];
        *pos += 1;
        let payload = (byte & 0x7F) as u64;
        if i == 9 {
            // The tenth byte: one value bit allowed and no continuation.
            if byte & 0xFE != 0 {
                return Err(Refusal::LebOverflow);
            }
            result |= payload << 63;
            if payload == 0 {
                return Err(Refusal::LebNonMinimal);
            }
            return Ok(result);
        }
        result |= payload << shift;
        if byte & 0x80 == 0 {
            if payload == 0 && i > 0 {
                return Err(Refusal::LebNonMinimal);
            }
            return Ok(result);
        }
        shift += 7;
    }
    Err(Refusal::LebOverflow)
}

// ---- The form-1 table frame core (docs/SPEC-TABLES.md §3) ----

pub const FORM1: u8 = 1;
pub const FORM3: u8 = 3;
pub const MAX_ID_TABLE_ENTRIES: u64 = 4096;

/// fnv1a64, the one id-table hash (docs/SPEC-TABLES.md §3, §5).
pub fn fnv1a64(name: &[u8]) -> u64 {
    let mut h: u64 = 0xcbf2_9ce4_8422_2325;
    for &b in name {
        h ^= b as u64;
        h = h.wrapping_mul(0x0000_0100_0000_01b3);
    }
    h
}

/// The id table read from the end of a form-1 file.
pub struct IdTable {
    pub ids: Vec<u64>,
}

/// The §4 load report: a refusal's reason is here, never only in the return.
#[derive(Debug, Clone)]
pub struct LoadReport {
    pub unknown: u64,
    pub widened: u64,
    pub retained: u64,
    pub retain_lost: u64,
    pub refused: bool,
    pub reason: Option<Refusal>,
}

impl LoadReport {
    pub fn new() -> LoadReport {
        LoadReport {
            unknown: 0,
            widened: 0,
            retained: 0,
            retain_lost: 0,
            refused: false,
            reason: None,
        }
    }

    fn refuse(reason: Refusal) -> LoadReport {
        LoadReport {
            refused: true,
            reason: Some(reason),
            ..LoadReport::new()
        }
    }
}

fn read_id_table(bytes: &[u8], body_end: usize) -> RResult<IdTable> {
    if bytes.len() < body_end + 8 {
        return Err(Refusal::WireDamaged);
    }
    let count = u64::from_le_bytes(bytes[bytes.len() - 8..].try_into().unwrap());
    if count > MAX_ID_TABLE_ENTRIES {
        return Err(Refusal::WireDamaged);
    }
    let entries_len = count as usize * 8;
    if bytes.len() < body_end + entries_len + 8 {
        return Err(Refusal::WireDamaged);
    }
    let start = bytes.len() - 8 - entries_len;
    let mut ids = Vec::with_capacity(count as usize);
    for i in 0..count as usize {
        let off = start + i * 8;
        ids.push(u64::from_le_bytes(bytes[off..off + 8].try_into().unwrap()));
    }
    let mut sorted = ids.clone();
    sorted.sort_unstable();
    for w in sorted.windows(2) {
        if w[0] == w[1] {
            return Err(Refusal::WireDamaged);
        }
    }
    Ok(IdTable { ids })
}

/// An empty form-1 file: form byte, the root body's zero reference, and the
/// trailing id table whose entry count is zero.
pub fn write_form1_empty() -> Vec<u8> {
    let mut out = Vec::new();
    out.push(FORM1);
    out.push(0);
    out.extend_from_slice(&0u64.to_le_bytes());
    out
}

/// Read a form-1 file whose root body is empty (the foundation frame).
pub fn read_form1(bytes: &[u8]) -> RResult<LoadReport> {
    if bytes.is_empty() {
        return Err(Refusal::WireDamaged);
    }
    if bytes[0] != FORM1 {
        return Err(Refusal::UnknownForm);
    }
    if bytes.len() < 9 {
        return Err(Refusal::WireDamaged);
    }
    let count = u64::from_le_bytes(bytes[bytes.len() - 8..].try_into().unwrap());
    if count > MAX_ID_TABLE_ENTRIES {
        return Err(Refusal::WireDamaged);
    }
    let entries_len = count as usize * 8;
    if bytes.len() < 1 + entries_len + 8 {
        return Err(Refusal::WireDamaged);
    }
    let body_end = bytes.len() - 8 - entries_len;
    // The foundation reads an empty root body: exactly one zero reference.
    if body_end != 2 || bytes[1] != 0 {
        return Err(Refusal::WireDamaged);
    }
    let _table = read_id_table(bytes, body_end)?;
    Ok(LoadReport::new())
}
`
