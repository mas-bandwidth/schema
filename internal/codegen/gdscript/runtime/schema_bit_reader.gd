# The GDScript port's bit reader (docs/PORT-GDSCRIPT.md, THE RUNTIME; the
# format is third_party/serialize.py/STANDARD.md, format 2.0).
#
# A cursor over the caller's PackedByteArray: bits are read least significant
# first, a value wider than 32 bits is two groups, the low 32 first. Every read
# is refused for one of the closed list of reasons below and the refusal is
# TERMINAL: the first reason is kept, and every later read on this reader
# refuses too, consumes nothing and returns the zero of its kind. A read never
# throws on hostile bytes. The caller checks `failed` after the reads whose
# value it stores, so a refused scalar never reaches its destination.
#
# GDScript has one integer, a signed 64-bit two's-complement value, and no
# unsigned 64-bit type: a uint64 is its 64-bit pattern held in that int, and
# every unsigned comparison or offset below goes through the helpers at the
# foot of this file, which never overflow (an int64 overflow in GDScript is C++
# signed overflow underneath, which this runtime does not lean on).
#
# This file is the foundation's. A card adds an operation in a NEW runtime file
# (schema_<op>.gd) whose static functions take this reader; it never edits
# this one.
extends RefCounted

const PAST_END := "past_end"
const VALUE_OUT_OF_RANGE := "value_out_of_range"
const NONZERO_PADDING := "nonzero_padding"
const TRAILING_DATA := "trailing_data"
const NON_FINITE_FLOAT := "non_finite_float"
const INVALID_UTF8 := "invalid_utf8"
const EMBEDDED_NUL := "embedded_nul"
const NON_CANONICAL := "non_canonical"
const REJECTED := "rejected"

const M32 := 0xFFFFFFFF
const SIGN := -9223372036854775807 - 1

var data: PackedByteArray
var bit_index: int = 0
var bit_limit: int = 0
var failed: bool = false
var reason: String = ""
var _scratch := PackedByteArray()


func _init(bytes: PackedByteArray = PackedByteArray()) -> void:
	data = bytes
	bit_limit = bytes.size() * 8
	_scratch.resize(8)


# refuse latches the first refusal; a later one is its echo and changes nothing.
# An unknown reason, or none, is the caller refusing without saying why, which
# the format spells `rejected`.
func refuse(why: String) -> void:
	if failed:
		return
	match why:
		PAST_END, VALUE_OUT_OF_RANGE, NONZERO_PADDING, TRAILING_DATA, NON_FINITE_FLOAT, INVALID_UTF8, EMBEDDED_NUL, NON_CANONICAL, REJECTED:
			reason = why
		_:
			reason = REJECTED
	failed = true


# reject is the caller refusing a value whose bytes broke no rule.
func reject() -> void:
	refuse(REJECTED)


func remaining_bits() -> int:
	return bit_limit - bit_index


# can_read is true when the reader has not failed and n more bits remain; when
# they do not, it latches past_end. A zero-bit read on a live reader succeeds.
func can_read(n: int) -> bool:
	if failed:
		return false
	if n > bit_limit - bit_index:
		refuse(PAST_END)
		return false
	return true


# _group reads n bits, 0 <= n <= 32, the room already checked.
func _group(n: int) -> int:
	var v := 0
	var got := 0
	while got < n:
		var off := bit_index & 7
		var take := mini(8 - off, n - got)
		var b := (data[bit_index >> 3] >> off) & ((1 << take) - 1)
		v |= b << got
		got += take
		bit_index += take
	return v


# read_bits reads an n-bit unsigned value, 1 <= n <= 64: one group up to 32
# bits, else the low 32 bits then the high n - 32. A 64-bit value comes back as
# its two's-complement pattern.
func read_bits(n: int) -> int:
	if n < 1 or n > 64:
		refuse(REJECTED)
		return 0
	if not can_read(n):
		return 0
	if n <= 32:
		return _group(n)
	var lo := _group(32)
	var hi := _group(n - 32)
	return lo | (hi << 32)


func read_bool() -> bool:
	return read_bits(1) == 1


# read_align consumes the zero bits up to the next byte boundary; a set
# padding bit is nonzero_padding. Aligned already, it reads nothing.
func read_align() -> bool:
	if failed:
		return false
	var pad := (8 - (bit_index & 7)) & 7
	if pad == 0:
		return true
	if not can_read(pad):
		return false
	if _group(pad) != 0:
		refuse(NONZERO_PADDING)
		return false
	return true


# read_int is the ranged 32-bit integer: bits_required(min, max) bits holding
# value - min; a degenerate range reads nothing and answers min. An offset
# past the span is value_out_of_range, refused before the value is formed.
func read_int(min_value: int, max_value: int) -> int:
	if failed:
		return 0
	var span := max_value - min_value
	var bits := bit_length(span)
	if bits == 0:
		return min_value
	var off := read_bits(bits)
	if failed:
		return 0
	if off > span:
		refuse(VALUE_OUT_OF_RANGE)
		return 0
	return min_value + off


# read_int64 is the ranged 64-bit integer, the span and the offset taken in
# the unsigned 64-bit domain, so [INT64_MIN, INT64_MAX] is exact.
func read_int64(min_value: int, max_value: int) -> int:
	if failed:
		return 0
	var span := sub64(max_value, min_value)
	var bits := bit_length(span)
	if bits == 0:
		return min_value
	var off := read_bits(bits)
	if failed:
		return 0
	if ult(span, off):
		refuse(VALUE_OUT_OF_RANGE)
		return 0
	return add64(min_value, off)


# read_float_bits reads a float32's 32 raw bits and refuses a NaN or an
# infinity (exponent all ones) as non_finite_float. The bits never pass through
# a float on their way in.
func read_float_bits() -> int:
	var b := read_bits(32)
	if failed:
		return 0
	if (b & 0x7F800000) == 0x7F800000:
		refuse(NON_FINITE_FLOAT)
		return 0
	return b


# read_float answers the float32 as a GDScript float (a double): every finite
# float32, the subnormals and -0.0 included, is exact in a double.
func read_float() -> float:
	var b := read_float_bits()
	if failed:
		return 0.0
	_scratch.encode_u32(0, b)
	return _scratch.decode_float(0)


# read_double_bits reads a float64's 64 raw bits, low group first, and refuses
# a non-finite pattern.
func read_double_bits() -> int:
	var b := read_bits(64)
	if failed:
		return 0
	if ((b >> 32) & 0x7FF00000) == 0x7FF00000:
		refuse(NON_FINITE_FLOAT)
		return 0
	return b


func read_double() -> float:
	var b := read_double_bits()
	if failed:
		return 0.0
	_scratch.encode_s64(0, b)
	return _scratch.decode_double(0)


# read_bytes aligns first (refusing set padding before it looks at the
# payload), then answers count raw bytes.
func read_bytes(count: int) -> PackedByteArray:
	if not read_align():
		return PackedByteArray()
	if count < 0:
		refuse(REJECTED)
		return PackedByteArray()
	if not can_read(count * 8):
		return PackedByteArray()
	var start := bit_index >> 3
	bit_index += count * 8
	return data.slice(start, start + count)


# read_end is the end of the top-level object: a whole byte left over is
# trailing_data (checked first), a set bit in the final byte's unused bits is
# nonzero_padding. An accepted end consumes the padding, so nothing is left.
func read_end() -> bool:
	if failed:
		return false
	var used := (bit_index + 7) >> 3
	if data.size() > used:
		refuse(TRAILING_DATA)
		return false
	var off := bit_index & 7
	if off != 0 and (data[bit_index >> 3] >> off) != 0:
		refuse(NONZERO_PADDING)
		return false
	bit_index = bit_limit
	return true


# ---- unsigned 64-bit arithmetic over the signed int, overflow-free ----

# bit_length is the number of bits an unsigned 64-bit pattern needs.
static func bit_length(x: int) -> int:
	if x < 0:
		return 64
	var n := 0
	while x != 0:
		x >>= 1
		n += 1
	return n


# ult is the unsigned 64-bit a < b.
static func ult(a: int, b: int) -> bool:
	return (a ^ SIGN) < (b ^ SIGN)


# add64 is a + b modulo 2^64, carried in 32-bit halves.
static func add64(a: int, b: int) -> int:
	var lo := (a & M32) + (b & M32)
	var hi := ((a >> 32) & M32) + ((b >> 32) & M32) + (lo >> 32)
	return ((hi & M32) << 32) | (lo & M32)


# sub64 is a - b modulo 2^64.
static func sub64(a: int, b: int) -> int:
	return add64(a, add64(~b, 1))
