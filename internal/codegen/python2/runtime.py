"""The python2 schema runtime.

This module is the clean-room runtime the generated python2 modules import.
It implements the packet wire (docs/PACKET-WIRE-ALGORITHM.md) and the core of
the table wire (docs/SPEC-TABLES.md section 3): LSB-first bit streams with
64-bit little-endian words, canonical unsigned LEB128, the FNV-1a 64 name hash,
the id table, and the Refused / InvalidValue error classes.

Everything here is written from the spec pages named above and from
docs/FIXED-FORM-ALGORITHM.md. It is not derived from any other backend's
runtime.
"""

from __future__ import annotations

__all__ = [
    "Refused",
    "InvalidValue",
    "fnv1a64",
    "uleb128_encode",
    "uleb128_decode",
    "validate_utf8",
    "encode_f32",
    "encode_f64",
    "decode_f32",
    "decode_f64",
    "PacketWriter",
    "PacketReader",
    "LoadReport",
    "IdTable",
    "TableWriter",
    "TableReader",
    "read_variable_body",
    "VARIABLE_FORM",
    "KIND_BOOL",
    "KIND_U8",
    "KIND_U16",
    "KIND_U32",
    "KIND_U64",
]

# ---- error classes ---------------------------------------------------------

class Refused(Exception):
    """A READ refusal (SPEC §5): the input is not a value the declaration
    admits, and nothing further is decoded. The payload is a reason name."""


class InvalidValue(Exception):
    """A WRITE refusal (SPEC §5.1): the value handed to a writer is not a
    value the declaration admits. Python refuses it in every build."""


# ---- the name hash (docs/SPEC-TABLES.md §5) --------------------------------

_FNV_OFFSET = 0xCBF29CE484222325
_FNV_PRIME = 0x100000001B3


def fnv1a64(data):
    """FNV-1a 64 over the bytes of a name, no fold and no rebound."""
    h = _FNV_OFFSET
    for b in data:
        h ^= b
        h = (h * _FNV_PRIME) & 0xFFFFFFFFFFFFFFFF
    return h


# ---- canonical unsigned LEB128 (docs/SPEC-TABLES.md §3) --------------------

def uleb128_encode(value):
    """The one canonical spelling of a u64: seven value bits a byte, the
    lowest group first, the high bit set on every byte but the last."""
    if value < 0 or value > 0xFFFFFFFFFFFFFFFF:
        raise InvalidValue("leb128 overflow")
    out = bytearray()
    while True:
        b = value & 0x7F
        value >>= 7
        if value:
            out.append(b | 0x80)
        else:
            out.append(b)
            return bytes(out)


def uleb128_decode(buf, pos):
    """Decode one canonical unsigned LEB128 at buf[pos:], returning
    (value, new_pos). A truncated, overflowed, or non-minimal encoding raises
    Refused."""
    result = 0
    shift = 0
    for i in range(10):
        if pos + i >= len(buf):
            raise Refused("leb128 truncated")
        b = buf[pos + i]
        if i == 9 and b > 1:
            # the tenth byte may carry only the 64th value bit, and must end.
            raise Refused("leb128 overflow")
        result |= (b & 0x7F) << shift
        if not (b & 0x80):
            if i > 0 and (b & 0x7F) == 0:
                raise Refused("leb128 non-minimal")
            return result, pos + i + 1
        shift += 7
    raise Refused("leb128 overflow")


# ---- strict UTF-8 (docs/PACKET-WIRE-ALGORITHM.md §3.6) ---------------------

def validate_utf8(data):
    """Well-formed UTF-8 under Unicode Table 3-7, with no interior NUL check
    here (callers add it where the rule demands). Overlong forms, encoded
    surrogates, code points above 0x10FFFF, truncated sequences, bare
    continuations, and 0xFE / 0xFF all raise Refused."""
    i = 0
    n = len(data)
    while i < n:
        b = data[i]
        if b < 0x80:
            i += 1
            continue
        if b < 0xC2:
            # 0x80..0xBF bare continuation, 0xC0/0xC1 overlong lead.
            raise Refused("utf8")
        if b < 0xE0:
            if i + 1 >= n or data[i + 1] & 0xC0 != 0x80:
                raise Refused("utf8")
            i += 2
            continue
        if b < 0xF0:
            if i + 2 >= n:
                raise Refused("utf8")
            b1 = data[i + 1]
            b2 = data[i + 2]
            if b1 & 0xC0 != 0x80 or b2 & 0xC0 != 0x80:
                raise Refused("utf8")
            if b == 0xE0 and b1 < 0xA0:
                raise Refused("utf8")
            if b == 0xED and b1 >= 0xA0:
                raise Refused("utf8")  # surrogate U+D800..U+DFFF
            i += 3
            continue
        if b < 0xF5:
            if i + 3 >= n:
                raise Refused("utf8")
            b1 = data[i + 1]
            b2 = data[i + 2]
            b3 = data[i + 3]
            if b1 & 0xC0 != 0x80 or b2 & 0xC0 != 0x80 or b3 & 0xC0 != 0x80:
                raise Refused("utf8")
            if b == 0xF0 and b1 < 0x90:
                raise Refused("utf8")  # overlong
            if b == 0xF4 and b1 >= 0x90:
                raise Refused("utf8")  # above 0x10FFFF
            i += 4
            continue
        raise Refused("utf8")  # 0xF5..0xFF


# ---- plain floats (docs/PACKET-WIRE-ALGORITHM.md §2.4) ---------------------

import struct as _struct


def encode_f32(value):
    """The IEEE-754 bit pattern of a finite float32 as a 32-bit int."""
    if not _isfinite(value):
        raise InvalidValue("non_finite_float")
    return _struct.unpack("<I", _struct.pack("<f", value))[0]


def encode_f64(value):
    if not _isfinite(value):
        raise InvalidValue("non_finite_float")
    return _struct.unpack("<Q", _struct.pack("<d", value))[0]


def decode_f32(bits):
    value = _struct.unpack("<f", _struct.pack("<I", bits & 0xFFFFFFFF))[0]
    if not _isfinite(value):
        raise Refused("non_finite_float")
    return value


def decode_f64(bits):
    value = _struct.unpack("<d", _struct.pack("<Q", bits & 0xFFFFFFFFFFFFFFFF))[0]
    if not _isfinite(value):
        raise Refused("non_finite_float")
    return value


def _isfinite(value):
    import math as _math
    return _math.isfinite(value)


# ---- the packet wire (docs/PACKET-WIRE-ALGORITHM.md §1) --------------------

_MASK64 = 0xFFFFFFFFFFFFFFFF


class PacketWriter:
    """An LSB-first bit writer over 64-bit little-endian words."""

    def __init__(self, max_bytes):
        if max_bytes < 0 or max_bytes % 8 != 0:
            raise ValueError("max_bytes must be a non-negative multiple of 8")
        self._words = []
        self._scratch = 0
        self._scratch_bits = 0
        self._bits_written = 0
        self._max_bytes = max_bytes

    def put_bits(self, value, n):
        if n < 1 or n > 32:
            raise ValueError("put_bits width is [1, 32]")
        value &= (1 << n) - 1
        if self._bits_written + n > 8 * self._max_bytes:
            raise InvalidValue("packet buffer overflow")
        self._scratch |= value << self._scratch_bits
        new = self._scratch_bits + n
        if new >= 64:
            self._words.append(self._scratch & _MASK64)
            self._scratch = value >> (64 - self._scratch_bits)
            self._scratch_bits = new - 64
        else:
            self._scratch_bits = new
        self._bits_written += n

    def put_value(self, value, n):
        if n < 1 or n > 64:
            raise ValueError("put_value width is [1, 64]")
        if n <= 32:
            self.put_bits(value & ((1 << n) - 1), n)
        else:
            self.put_bits(value & 0xFFFFFFFF, 32)
            self.put_bits((value >> 32) & ((1 << (n - 32)) - 1), n - 32)

    def align(self):
        rem = self._bits_written % 8
        if rem != 0:
            self.put_bits(0, 8 - rem)

    @property
    def bits_written(self):
        return self._bits_written

    def finish(self):
        """Flush the scratch qword and return the bytes written."""
        if self._scratch_bits != 0:
            self._words.append(self._scratch & _MASK64)
            self._scratch = 0
            self._scratch_bits = 0
        out = bytearray()
        for w in self._words:
            out += w.to_bytes(8, "little")
        return bytes(out[: (self._bits_written + 7) // 8])


class PacketReader:
    """An LSB-first bit reader over 64-bit little-endian words. The caller
    hands a buffer that extends at least eight bytes past num_bytes; those
    slack bytes are loaded and never interpreted."""

    def __init__(self, data, num_bytes):
        self._data = data
        self._num_bytes = num_bytes
        self._bits_read = 0

    def get_bits(self, n):
        if n < 1 or n > 32:
            raise ValueError("get_bits width is [1, 32]")
        if self._bits_read + n > 8 * self._num_bytes:
            raise Refused("exhausted")
        idx = self._bits_read >> 3
        window = int.from_bytes(self._data[idx:idx + 8].ljust(8, b"\x00"), "little")
        out = (window >> (self._bits_read & 7)) & ((1 << n) - 1)
        self._bits_read += n
        return out

    def get_value(self, n):
        if n < 1 or n > 64:
            raise ValueError("get_value width is [1, 64]")
        if n <= 32:
            return self.get_bits(n)
        lo = self.get_bits(32)
        hi = self.get_bits(n - 32)
        return (hi << 32) | lo

    def align(self):
        rem = self._bits_read % 8
        if rem != 0:
            if self.get_bits(8 - rem) != 0:
                raise Refused("nonzero padding")

    @property
    def bits_read(self):
        return self._bits_read

    def end(self):
        """The one END after the top-level object: refuse a whole byte left
        over, or nonzero unused bits in the final byte."""
        remaining = 8 * self._num_bytes - self._bits_read
        if remaining >= 8:
            raise Refused("trailing bytes")
        if remaining == 0:
            return
        if self.get_bits(remaining) != 0:
            raise Refused("nonzero padding")


# ---- the table wire (docs/SPEC-TABLES.md §3) -------------------------------

VARIABLE_FORM = 1

KIND_BOOL = 1
KIND_U8 = 6
KIND_U16 = 7
KIND_U32 = 8
KIND_U64 = 9

_KIND_WIDTH = {
    KIND_BOOL: 1,
    KIND_U8: 1,
    KIND_U16: 2,
    KIND_U32: 4,
    KIND_U64: 8,
}

ID_TABLE_BOUND = 4096


class LoadReport:
    """The read report (docs/SPEC-TABLES.md §4): counters a load moves, and a
    refusal flag with a reason name. Counters are diagnostics and never select
    the verdict."""

    def __init__(self):
        self.unknown = 0
        self.widened = 0
        self.retained = 0
        self.retain_lost = 0
        self.malformed = False
        self.reason = ""

    def refused(self, reason):
        self.malformed = True
        self.reason = reason


class IdTable:
    """The id table in first-use order, and the reference it assigns."""

    def __init__(self):
        self._ids = []

    def reference(self, id_):
        for i, e in enumerate(self._ids):
            if e == id_:
                return i + 1
        self._ids.append(id_)
        return len(self._ids)

    def entries(self):
        return list(self._ids)


class TableWriter:
    """A form-1 (variable) table writer. The root body is fields in declared
    order, each `reference, kind (u8), payload`, terminated by a zero
    reference; the id table rides at the end, entries in first-use order."""

    def __init__(self):
        self._table = IdTable()
        self._body = bytearray()

    def write_bool(self, id_, value):
        ref = self._table.reference(id_)
        self._body += uleb128_encode(ref)
        self._body.append(KIND_BOOL)
        self._body.append(1 if value else 0)

    def write_uint(self, id_, kind, value):
        if kind not in (KIND_U8, KIND_U16, KIND_U32, KIND_U64):
            raise InvalidValue("bad uint kind")
        width = _KIND_WIDTH[kind]
        lo = 0
        hi = (1 << (8 * width)) - 1
        if value < lo or value > hi:
            raise InvalidValue("uint out of range")
        ref = self._table.reference(id_)
        self._body += uleb128_encode(ref)
        self._body.append(kind)
        self._body += value.to_bytes(width, "little")

    def finish(self):
        out = bytearray([VARIABLE_FORM])
        out += self._body
        out.append(0)  # the zero reference terminator
        for id_ in self._table._ids:
            out += id_.to_bytes(8, "little")
        out += len(self._table._ids).to_bytes(8, "little")
        return bytes(out)


def read_variable_body(data):
    """Parse a form-1 file: read the form byte, resolve the id table from the
    end, and return (entries, body) with the table's framing validated. A
    malformed file raises Refused."""
    if len(data) < 9:
        raise Refused("truncated")
    if data[0] != VARIABLE_FORM:
        raise Refused("form")
    count = int.from_bytes(data[-8:], "little")
    if count > ID_TABLE_BOUND:
        raise Refused("wire_damaged")
    if len(data) < 1 + 8 + 8 * count:
        raise Refused("wire_damaged")
    entries_start = len(data) - 8 - 8 * count
    entries = []
    for i in range(count):
        entries.append(
            int.from_bytes(data[entries_start + 8 * i:entries_start + 8 * i + 8], "little")
        )
    if len(set(entries)) != count:
        raise Refused("wire_damaged")
    body = data[1:entries_start]
    return entries, body


class TableReader:
    """A form-1 reader over one resolved body: walk the fields until the zero
    reference, resolving each reference against the id table, and hand each
    (id, kind, payload) to a callback."""

    def __init__(self, entries):
        self._entries = entries

    def walk(self, body, on_field):
        pos = 0
        while True:
            ref, pos = uleb128_decode(body, pos)
            if ref == 0:
                if pos != len(body):
                    raise Refused("wire_damaged")
                return
            if ref > len(self._entries):
                raise Refused("wire_damaged")
            id_ = self._entries[ref - 1]
            if pos >= len(body):
                raise Refused("wire_damaged")
            kind = body[pos]
            pos += 1
            width = _KIND_WIDTH.get(kind)
            if width is None:
                raise Refused("wire_damaged")
            if pos + width > len(body):
                raise Refused("wire_damaged")
            payload = body[pos:pos + width]
            pos += width
            on_field(id_, kind, payload)
